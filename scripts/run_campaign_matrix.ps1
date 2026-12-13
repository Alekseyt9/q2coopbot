#requires -Version 7.4
# Local cooperative servers only. Starts on later visits are independent
# segments with stock inventory. Never splice those into an end-to-end run.
[CmdletBinding()]
param(
    [string]$Weights,
    [string]$CandidateWeights,
    [ValidateNotNullOrEmpty()][int[]]$StartVisits = @(0),
    [ValidateNotNullOrEmpty()][int[]]$Seeds = @(103),
    [ValidateSet('u1','candidate','rules','spacing','escape','resupply')][string[]]$Arms = @('u1'),
    [ValidateRange(1,16)][int]$Parallelism = 3,
    [ValidateRange(1024,65535)][int]$FirstPort = 32700,
    [ValidateRange(20,3000000)][int]$Frames = 18000,
    [ValidateRange(0,200000)][int]$WallSeconds = 0,
    [ValidateRange(0,63)][int]$StopAfterTransitions = 0,
    [switch]$StopAtStall,
    [switch]$FullTrace,
    [switch]$NavigationTrace,
    [switch]$RecordDemo,
    [switch]$PlanOnly
)

$ErrorActionPreference = 'Stop'
if ($FullTrace -and $NavigationTrace) { throw 'Choose either FullTrace or NavigationTrace' }
$root = Split-Path $PSScriptRoot -Parent
$profilePath = Join-Path $PSScriptRoot 'campaign_profile.json'
$plan = Get-Content -Raw -LiteralPath $profilePath | ConvertFrom-Json -AsHashtable
if ($plan.route.Count -ne $plan.start_spots.Count -or $plan.route[0] -cne 'base1' -or $plan.route[-1] -cne 'boss2') { throw 'Bad campaign route or spawn list' }
foreach ($name in $plan.route + $plan.unit_maps) {
    if ($name -cnotmatch '^[a-z0-9_]{1,32}$') { throw 'Bad campaign map' }
}
if (!$Arms.Count) { throw 'Select at least one arm' }
if ($Arms.Where({$_ -notin 'rules','candidate'}).Count -and !$PlanOnly) {
    if (!$Weights) { throw 'Pass -Weights for U1' }
    $Weights = (Resolve-Path -LiteralPath $Weights).Path
}
if ($Arms -contains 'candidate' -and !$PlanOnly) {
    if (!$CandidateWeights) { throw 'Pass -CandidateWeights for the candidate arm' }
    $CandidateWeights = (Resolve-Path -LiteralPath $CandidateWeights).Path
}
if (!$WallSeconds) { $WallSeconds = [int][Math]::Ceiling($Frames/15.0) + 35 }
$queue = [Collections.Generic.Queue[object]]::new()
foreach ($seed in $Seeds) {
    if ($seed -lt 0) { throw 'Seed must be nonnegative' }
    foreach ($index in $StartVisits) {
        if ($index -lt 0 -or $index -ge $plan.route.Count) { throw "Invalid visit $index" }
        $map = $plan.route[$index]
        $entry = $map
        $spot = $plan.start_spots[$index]
        if ($spot -cnotmatch '^[a-zA-Z0-9_]{0,32}$') { throw "Bad start spot for visit $index" }
        if ($spot) { $entry += '$' + $spot }
        foreach ($arm in $Arms) {
            $port = $FirstPort + $queue.Count
            if ($port -gt 65535) { throw 'Not enough ports in requested range' }
            $queue.Enqueue([ordered]@{
                port=$port; arm=$arm; seed=$seed; start_visit=$index; entry=$entry
                independent_segment=($index -ne 0); frame_budget=$Frames; wall_budget=$WallSeconds
                stop_after_transitions=$StopAfterTransitions; stop_at_stall=[bool]$StopAtStall
                full_trace=[bool]$FullTrace; navigation_trace=[bool]$NavigationTrace
            })
        }
    }
}
if ($PlanOnly) { $queue.ToArray() | ConvertTo-Json -AsArray; return }
if (Get-NetUDPEndpoint -LocalPort @($queue.ToArray() | ForEach-Object { $_.port }) -ErrorAction SilentlyContinue) { throw 'UDP port in use' }

$out = Join-Path $root ("workspace/artifacts/u1-matrix-{0}-{1}" -f $FirstPort,(Get-Date -Format yyyyMMdd-HHmmss-fff))
$source = Join-Path $root 'workspace/runtime/q2go/baseq2'
$engine = (Resolve-Path -LiteralPath "$root/../yquake2/build/codex-speed-test/release").Path
$client = "$out/q2coopbot.exe"
$analyzer = "$out/q2campaign-report.exe"
$active = [Collections.Generic.List[object]]::new()
$results = [Collections.Generic.List[object]]::new()
$expectedCount = $queue.Count

function Write-Record($Data, [string]$Path) {
    [IO.File]::WriteAllText("$Path.tmp", ($Data | ConvertTo-Json -Depth 14), [Text.UTF8Encoding]::new($false))
    [IO.File]::Move("$Path.tmp",$Path,$true)
}
function Stop-LocalProcess($Process) {
    if ($null -ne $Process -and !$Process.HasExited) { $Process.Kill(); $Process.WaitForExit() }
}
function Start-Trial($Trial) {
    $dir = Join-Path $out "chain-$($Trial.port)"
    $runtime = Join-Path $dir 'runtime'
    $assets = Join-Path $runtime 'baseq2'
    New-Item -ItemType Directory -Path $assets | Out-Null
    $Trial.started = [DateTimeOffset]::Now.ToString('o')
    $Trial.environment = [ordered]@{}
    foreach ($key in $plan.environment.Keys) { $Trial.environment[$key] = $plan.environment[$key] }
    $Trial.environment.Q2_CAMPAIGN_CLOSE_SPACING = if ($Trial.arm -eq 'spacing') {'1'} else {'0'}
    $Trial.environment.Q2_CAMPAIGN_COMBAT_WALL = if ($Trial.arm -eq 'escape') {'1'} else {'0'}
    $Trial.environment.Q2_CAMPAIGN_RESPAWN_SUPPLIES = if ($Trial.arm -eq 'resupply') {'1'} else {'0'}
    $envMap = @{}
    # Avoid inheriting experiment switches from an earlier interactive run.
    foreach ($key in [Environment]::GetEnvironmentVariables().Keys) {
        if ($key -match '^Q2_|^Q2COOPBOT_') { $envMap[$key] = $null }
    }
    foreach ($key in $Trial.environment.Keys) { $envMap[$key] = $Trial.environment[$key] }
    $combat = @{mode='rules'}
    if ($Trial.arm -ne 'rules') {
        $provider = if ($Trial.arm -eq 'candidate') { "$out/candidate.json" } else { "$out/weights.json" }
        $Trial.weights_sha256 = if ($Trial.arm -eq 'candidate') { $hashes.candidate } else { $hashes.weights }
        $combat = @{mode='learned'; provider_file=$provider; checked_wall_slide=$true; execution_contract='stock_weapons_fire_v1'}
    }
    $route = @($plan.route[$Trial.start_visit..($plan.route.Count - 1)])
    if ($route.Count -eq 1) { $route = @() }
    $cfg = @{
        server=@{host='127.0.0.1'; port=$Trial.port}
        client=@{name='U1'; game_dir=$assets; aas_dir="$out/maps"}
        combat=$combat
        run=@{mode='campaign'; duration=("$WallSeconds" + 's'); game_frames=$Frames; frame_paced=$true
            campaign_route=$route; campaign_unit_maps=$plan.unit_maps}
        output=@{trace_jsonl="$dir/bot.jsonl.gz"; combat_capture=$true; campaign_compact=(!$FullTrace)
            navigation_trace=[bool]$NavigationTrace
            record_demo=[bool]$RecordDemo; stop_file="$dir/stop"}
        test=@{campaign_combat_evaluation=$true}
    }
    if (!$route.Count) { $cfg.run.Remove('campaign_unit_maps') }
    Write-Record $cfg "$dir/config.json"
    & {
        param($runtimePath,$sourcePath,$enginePath)
        . "$PSScriptRoot/prepare_runtime.ps1" -FunctionsOnly
        foreach ($binary in 'q2ded.exe','baseq2/game.dll') {
            Install-RuntimeImmutable "$enginePath/$binary" "$runtimePath/$binary"
        }
        foreach ($pak in 'pak0.pak','pak1.pak','pak2.pak') {
            if (Test-Path -LiteralPath "$sourcePath/$pak") {
                Install-RuntimePak "$sourcePath/$pak" "$runtimePath/baseq2/$pak" "$root/workspace/build/runtime-paks"
            }
        }
    } $runtime $source "$out/engine"
    ('map "' + $Trial.entry + '"') | Set-Content -Encoding ascii -LiteralPath "$assets/entry.cfg"
    $Trial.server_args = "-portable +set ip 127.0.0.1 +set noipx 1 +set dedicated 1 +set coop 1 +set deathmatch 0 +set cheats 0 +set maxclients 4 +set port $($Trial.port) +set timescale 2 +set skill 1 +set g_test_damage 1 +set g_test_seed $($Trial.seed) +set sv_test_unlimited_loopback 1 +exec entry.cfg"
    $Trial.config_sha256 = (Get-FileHash -LiteralPath "$dir/config.json").Hash
    Write-Record $Trial "$dir/trial.json"
    $server = $bot = $null
    try {
        $server = Start-Process "$runtime/q2ded.exe" -WorkingDirectory $runtime -WindowStyle Hidden -PassThru -ArgumentList $Trial.server_args -RedirectStandardOutput "$dir/server.log" -RedirectStandardError "$dir/server.err"
        $until = [DateTime]::UtcNow.AddSeconds(15)
        do {
            Start-Sleep -Milliseconds 100
            if ($server.HasExited -or [DateTime]::UtcNow -gt $until) { throw "Server failed to start on $($Trial.port)" }
        } until (Get-NetUDPEndpoint -OwningProcess $server.Id -LocalPort $Trial.port -ErrorAction SilentlyContinue)
        if (Get-NetUDPEndpoint -OwningProcess $server.Id | Where-Object LocalAddress -NotIn '127.0.0.1','::1') { throw 'Server not loopback' }
        $bot = Start-Process $client -WorkingDirectory $dir -WindowStyle Hidden -PassThru -Environment $envMap -ArgumentList ('--config "' + "$dir/config.json" + '"') -RedirectStandardOutput "$dir/bot.log" -RedirectStandardError "$dir/bot.err"
        $Trial.client_pid = $bot.Id
        $Trial.server_pid = $server.Id
        Write-Record $Trial "$dir/trial.json"
        $active.Add(@{Trial=$Trial; Dir=$dir; Server=$server; Bot=$bot; Clock=[Diagnostics.Stopwatch]::StartNew(); Reason=''; Deadline=($WallSeconds+20)})
        Write-Host "Running $($Trial.port) $($Trial.entry) $($Trial.arm) seed $($Trial.seed)"
    } catch {
        Stop-LocalProcess $bot
        Stop-LocalProcess $server
        throw
    }
}
function Request-Finish($Task, [string]$Reason) {
    if (!$Task.Reason) {
        $Task.Reason = $Reason
        [IO.File]::WriteAllText("$($Task.Dir)/stop",$Reason)
        $Task.Deadline = $Task.Clock.Elapsed.TotalSeconds + 8
    }
}
function Complete-Trial($Task) {
    $record = $Task.Trial
    $dir = $Task.Dir
    $record.wall_seconds = [Math]::Round($Task.Clock.Elapsed.TotalSeconds,2)
    $record.exit_code = $Task.Bot.ExitCode
    $record.stop_reason = $Task.Reason
    $record.accepted = $false
    $record.completed_campaign = $false
    Stop-LocalProcess $Task.Server
    try {
        if ($Task.Bot.ExitCode -ne 0) { throw "Client exit $($Task.Bot.ExitCode)" }
        & $analyzer -dir $dir > "$dir/analysis.json" 2> "$dir/analysis.err"
        if ($LASTEXITCODE) { throw "Trace analysis failed, see $dir/analysis.err" }
        $r = Get-Content -LiteralPath "$dir/analysis.json" -Raw | ConvertFrom-Json
        $record.observed = @($r.visits | ForEach-Object {$_.map})
        $record.verified_visits = $r.verified_visits
        $record.last_verified_visit = $record.start_visit + $r.verified_visits - 1
        $record.route_mismatch = $r.route_mismatch
        $record.damage_telemetry_valid = $r.damage_telemetry_valid
        $record.deaths = $r.deaths
        $record.unknown_deaths = $r.unknown_deaths
        $record.episode_frames = $r.last_episode_frame
        $record.server_intervals = $r.server_intervals
        $record.objective_warnings = @($r.objective_warnings | Where-Object { $_ })
        $record.gaps = ($r.visits | Measure-Object frame_gaps -Sum).Sum
        $record.victory_screen = $r.boss2_victory_screen
        if (!$record.stop_reason) {
            $record.stop_reason = if ($r.boss2_victory_screen) { 'victory' }
                elseif ($r.server_intervals -ge $Frames) { 'frame_budget' }
                elseif (Test-Path -LiteralPath "$dir/stop") { 'external_stop' }
                elseif ($record.wall_seconds -ge $WallSeconds-1) { 'wall_budget' }
                else { 'early_exit' }
        }
        $record.accepted = ($r.verified_visits -gt 0 -and !$r.route_mismatch -and $r.damage_telemetry_valid -and
            $record.stop_reason -in 'victory','frame_budget','wall_budget','stall_60s','transition_limit')
        $record.completed_campaign = ($record.accepted -and !$record.independent_segment -and
            !$record.objective_warnings.Count -and $r.verified_visits -eq $plan.route.Count -and $r.boss2_victory_screen)
    } catch {
        if (!$record.stop_reason) { $record.stop_reason = 'error' }
        $record.error = $_.Exception.Message
    }
    Write-Record $record "$dir/result.json"
    $results.Add($record)
    Write-Host "Finished $($record.port) $($record.stop_reason) visits $($record.verified_visits) deaths $($record.deaths)"
}
function Publish-Results {
    # Trials are mutable ordered dictionaries. Select-Object/Sort-Object
    # would see their CLR properties instead of the recorded trial keys.
    $records = @($results | ForEach-Object { [pscustomobject]$_ } | Sort-Object port)
    Write-Record ([ordered]@{planned=$expectedCount; finished=$results.Count; running=@($active | ForEach-Object {$_.Trial.port}); results=$records}) "$out/results.json"
    $records | Select-Object port,seed,arm,entry,start_visit,stop_reason,accepted,verified_visits,server_intervals,episode_frames,gaps,deaths,unknown_deaths,victory_screen,completed_campaign,@{Name='observed';Expression={$_.observed -join ' -> '}},@{Name='objective_warnings';Expression={$_.objective_warnings -join ' | '}},route_mismatch,error |
        Export-Csv -NoTypeInformation -Encoding utf8 -LiteralPath "$out/results.csv"
}
Push-Location $root
try {
    New-Item -ItemType Directory -Path "$out/engine/baseq2","$out/maps" | Out-Null
    Write-Output $out
    Copy-Item -LiteralPath $profilePath -Destination "$out/profile.json"
    $hashes = [ordered]@{}
    foreach ($binary in 'q2ded.exe','baseq2/game.dll') {
        Copy-Item -LiteralPath "$engine/$binary" -Destination "$out/engine/$binary"
        $hashes[$binary] = (Get-FileHash -LiteralPath "$out/engine/$binary").Hash
    }
    # Pin a content-addressed copy per digest. Do not copy all AAS files
    # into every matrix or link directly to replaceable source files.
    & {
        param($dataPath, $matrixPath, $weightPath, $candidatePath, $levels)
        . "$PSScriptRoot/prepare_runtime.ps1" -FunctionsOnly
        if ($weightPath) { Install-RuntimeImmutable $weightPath "$matrixPath/weights.json" }
        if ($candidatePath) { Install-RuntimeImmutable $candidatePath "$matrixPath/candidate.json" }
        foreach ($level in $levels) {
            $src = "$dataPath/maps/$level.aas"
            $dst = "$matrixPath/maps/$level.aas"
            try { Install-SharedAAS $src $dst }
            catch [System.UnauthorizedAccessException], [System.IO.IOException] {
                # Windows machines without permission to create symlinks.
                [IO.File]::Copy($src, $dst)
            }
        }
    } $source $out $Weights $CandidateWeights @($plan.route + $plan.unit_maps | Sort-Object -Unique)
    if ($Weights) { $hashes.weights = (Get-FileHash -LiteralPath "$out/weights.json").Hash }
    if ($CandidateWeights) { $hashes.candidate = (Get-FileHash -LiteralPath "$out/candidate.json").Hash }
    if (($Arms -contains 'u1') -and ($Arms -contains 'candidate') -and $hashes.candidate -eq $hashes.weights) {
        throw 'Candidate and control have identical weights'
    }
    foreach ($pak in 'pak0.pak','pak1.pak','pak2.pak') {
        if (Test-Path -LiteralPath "$source/$pak") { $hashes[$pak] = (Get-FileHash -LiteralPath "$source/$pak").Hash }
    }
    foreach ($level in ($plan.route + $plan.unit_maps | Sort-Object -Unique)) {
        $hashes["$level.aas"] = (Get-FileHash -LiteralPath "$out/maps/$level.aas").Hash
    }
    go build -o $client ./cmd/q2coopbot
    if ($LASTEXITCODE) { throw 'Campaign client build failed' }
    go build -o $analyzer ./cmd/q2campaign-report
    if ($LASTEXITCODE) { throw 'Campaign reporter build failed' }
    $hashes.client = (Get-FileHash -LiteralPath $client).Hash
    $hashes.reporter = (Get-FileHash -LiteralPath $analyzer).Hash
    $hashes.profile = (Get-FileHash -LiteralPath "$out/profile.json").Hash
    $hashes.manager = (Get-FileHash -LiteralPath $PSCommandPath).Hash
    Write-Record ([ordered]@{version=1; sha256=$hashes; plan=$queue.ToArray(); weights_source=$Weights; candidate_source=$CandidateWeights; parallelism=$Parallelism; go=(go version)}) "$out/manifest.json"
    while ($queue.Count -or $active.Count) {
        $changed = $false
        while ($active.Count -lt $Parallelism -and $queue.Count) {
            $next = $queue.Dequeue()
            try { Start-Trial $next } catch {
                $next.accepted=$false
                $next.stop_reason='startup_error'
                $next.error=$_.Exception.Message
                $results.Add($next)
                Write-Warning $next.error
            }
            $changed = $true
        }
        foreach ($task in $active.ToArray()) {
            if (!$task.Bot.HasExited) {
                if ($task.Server.HasExited) { Request-Finish $task 'server_exit' }
                if ($task.Clock.Elapsed.TotalSeconds -gt $task.Deadline) {
                    $task.Reason = 'watchdog'
                    Stop-LocalProcess $task.Bot
                } elseif (($StopAtStall -or $StopAfterTransitions) -and !$task.Reason) {
                    $tail = Get-Content -LiteralPath "$($task.Dir)/bot.err" -Tail 40
                    foreach ($line in $tail) {
                        if ($StopAtStall -and $line -match 'campaign_stall .* threshold=600 ') { Request-Finish $task 'stall_60s' }
                        if ($line -match 'map observed=(\w+) frame=\d+ transitions=(\d+)') {
                            $actual = $Matches[1]
                            $changes = [int]$Matches[2]
                            $visit = $task.Trial.start_visit + $changes
                            if ($StopAtStall -and ($visit -ge $plan.route.Count -or $actual -cne $plan.route[$visit])) {
                                Request-Finish $task 'unexpected_map_change'
                            } elseif ($StopAfterTransitions -and $changes -ge $StopAfterTransitions) {
                                Request-Finish $task 'transition_limit'
                            }
                        }
                    }
                }
            }
            if ($task.Bot.HasExited) {
                Complete-Trial $task
                [void]$active.Remove($task)
                $changed = $true
            }
        }
        if ($changed) { Publish-Results }
        if ($active.Count) { Start-Sleep -Milliseconds 400 }
    }
    if ($results.Count -ne $expectedCount -or $results.Where({$_.error}).Count) { throw "Trial failures, see $out/results.json" }
} finally {
    foreach ($task in $active) {
        Stop-LocalProcess $task.Bot
        Stop-LocalProcess $task.Server
    }
    Pop-Location
}
