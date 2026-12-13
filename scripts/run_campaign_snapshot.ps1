#requires -Version 7.0
# Diagnostic only. Hold at a specified visit/region, save once, then
# start a fresh U1 client for each continuation from the same native package.
[CmdletBinding()]
param(
    [Parameter(Mandatory)][string]$Weights,
    [string]$ResumeFrom,
    [string[]]$Route = @('base1','base2','base3'),
    [string]$CaptureMap = 'base1',
    [ValidateRange(-1,500)][int]$CaptureIndex = -1,
    [ValidateRange(0,1000000)][int]$CaptureFromFrame = 0,
    [ValidateRange(24,120)][int]$BarrierLeadFrames = 30,
    [double[]]$CaptureCenter,
    [ValidateRange(0,65536)][double]$CaptureRadius = 0,
    [ValidateSet('','bunk1_descent','bunk1_bridge','bunk1_pool_button','ware1_train','ware1_third_cube','ware1_hoist','jail1_turbine')][string]$Milestone = '',
    [switch]$FullSourceTrace,
    [switch]$CompactReplays,
    [switch]$NavigationTrace,
    [ValidatePattern('^[a-z0-9_]{1,32}$')][string]$StartSpot,
    [switch]$CampaignProfile,
    [switch]$CombatWall,
    [switch]$Lockstep,
    [ValidateRange(1024,65535)][int]$Port = 31840,
    [ValidateRange(0,2147483647)][int]$Seed = 103,
    [ValidateRange(10,3600)][int]$CaptureSeconds = 120,
    [ValidateRange(20,3000)][int]$ResumeFrames = 100,
    [ValidateRange(1,20)][int]$Replays = 2
)
$ErrorActionPreference = 'Stop'
$root = Split-Path $PSScriptRoot -Parent
$prior = $null
if ($ResumeFrom) {
    $ResumeFrom = (Resolve-Path -LiteralPath $ResumeFrom).Path
    $prior = Get-Content -LiteralPath "$ResumeFrom/report.json" -Raw | ConvertFrom-Json
    if (!$prior.diagnostic_only -or !$prior.capture -or !$prior.last_load.world_unadvanced -or !$prior.last_load.rng_restored) {
        throw 'ResumeFrom requires a campaign checkpoint with verified native clock and RNG'
    }
    $Route = @($prior.route)
    $Seed = $prior.seed
    $CaptureMap = $prior.capture_map
    $CaptureIndex = $prior.capture_window.route_index
    if ($prior.start_spot) { $StartSpot = $prior.start_spot }
}
$index = if ($CaptureIndex -ge 0) { $CaptureIndex } else { [Array]::IndexOf($Route,$CaptureMap) }
if ($index -lt 0 -or $index -ge $Route.Length-1 -or $Route[$index] -cne $CaptureMap) { throw 'CaptureMap must match a nonterminal route visit' }
if ($Milestone -like 'bunk1_*' -and ($CaptureMap -ne 'bunk1' -or $Route[$index+1] -ne 'ware1')) { throw 'Expected bunk1 to ware1 for milestone' }
if ($Milestone -like 'ware1_*' -and ($CaptureMap -ne 'ware1' -or $Route[$index+1] -ne 'bunk1')) { throw 'Expected ware1 to bunk1 for milestone' }
$window = @{route_index=$index; min_frame=$CaptureFromFrame; milestone=$Milestone}
if ($Milestone -eq 'jail1_turbine' -and ($CaptureMap -ne 'jail1' -or $Route[$index+1] -ne 'jail2')) { throw 'Expected jail1 to jail2 for turbine capture' }
if ($prior) { $window = $prior.capture_window }
if ($CaptureCenter -or $CaptureRadius) {
    if ($CaptureCenter.Count -ne 3 -or $CaptureRadius -le 0) { throw 'Use three coordinates and a positive radius' }
    $window.center = $CaptureCenter
    $window.radius = $CaptureRadius
}
$features = @{}
if ($CampaignProfile) {
    $features = (Get-Content -Raw "$PSScriptRoot/campaign_profile.json" | ConvertFrom-Json -AsHashtable).environment
    $features.Q2_CAMPAIGN_COMBAT_WALL = if ($CombatWall) { '1' } else { '0' }
} elseif ($CombatWall) {
    throw 'CombatWall requires CampaignProfile'
}
foreach ($map in $Route) {
    if ($map -cnotmatch '^[a-z0-9_]{1,32}$') { throw 'Invalid map name' }
}
if (Get-NetUDPEndpoint -LocalPort $Port -ErrorAction SilentlyContinue) { throw 'UDP port in use' }
$Weights = (Resolve-Path -LiteralPath $Weights).Path
$out = Join-Path $root ("workspace/artifacts/u1-save-{0}-{1}" -f $Port,(Get-Date -Format yyyyMMdd-HHmmss-fff))
New-Item -ItemType Directory -Path $out | Out-Null
Write-Output $out
$runtime = Join-Path $out 'runtime'
$package = Join-Path $out 'checkpoint'
if ($prior) { $package = Join-Path $ResumeFrom 'checkpoint' }
$client = Join-Path $out 'q2coopbot.exe'
$tool = Join-Path $out 'q2checkpoint.exe'
$instance = [guid]::NewGuid().ToString('N')
$report = [ordered]@{
    diagnostic_only=$true; accepted=$false; seed=$Seed; route=$Route; capture_map=$CaptureMap
    resume_frames=$ResumeFrames; continuations=@(); weights_sha256=(Get-FileHash $Weights).Hash
    start_spot=$StartSpot; capture_window=$window; profile_environment=$features
    compact_replays=[bool]($CompactReplays -or $NavigationTrace); navigation_trace=[bool]$NavigationTrace
    resume_from=$ResumeFrom; lockstep_requested=[bool]$Lockstep
    stall_recovery=$(if ($CampaignProfile) { $features.Q2_CAMPAIGN_STALL_RECOVERY -eq '1' } else { $env:Q2_CAMPAIGN_STALL_RECOVERY -eq '1' })
}
function Start-SnapshotClient($config, $label) {
    $file = Join-Path $out "$label.json"
    $config | ConvertTo-Json -Depth 10 | Set-Content -LiteralPath $file -Encoding utf8
    Start-Process $client -ArgumentList "--config `"$file`"" -WindowStyle Hidden -PassThru @clientOptions `
        -RedirectStandardOutput (Join-Path $out "$label.log") -RedirectStandardError (Join-Path $out "$label.err")
}
function Invoke-SnapshotOperation($action,$extra,$label) {
    $op = @{version=1; action=$action; server="127.0.0.1:$Port"; instance=$instance
            runtime_root=$runtime; checkpoint_dir=$package; timeout_ms=10000} + $extra
    $path = Join-Path $out "$label.json"
    $op | ConvertTo-Json -Depth 8 | Set-Content -LiteralPath $path -Encoding utf8
    $result = & $tool --config $path 2> (Join-Path $out "$label.err")
    if ($LASTEXITCODE) {
        $reason = (Get-Content -LiteralPath "$out/$label.err" -Tail 1)
        if ($action -eq 'save' -and (Test-Path -LiteralPath "$out/source-control.json.state.json")) {
            $receipt = Get-Content -LiteralPath "$out/source-control.json.state.json" -Raw | ConvertFrom-Json
            if ($receipt.error) { $reason = "$reason ($($receipt.error), frame $($receipt.frame))" }
        }
        throw "Checkpoint $action failed. $reason. See $label.err"
    }
    $result | ConvertFrom-Json
}
function Get-LoadoutSignature($row) {
    if (!$row.inventory_known) { throw 'No inventory observation at checkpoint' }
    @($row.armor, $row.ammo, $row.weapon, ($row.inventory | Sort-Object id | ConvertTo-Json -Compress)) -join '|'
}
function Get-WorldSignature($row) {
    $state = [ordered]@{
        map=$row.map; self=$row.self; velocity=$row.self_velocity; angles=$row.view_angles
        ground=$row.on_ground; health=$row.health; gun_frame=$row.gun_frame
        loadout=(Get-LoadoutSignature $row); pm_type=$row.pm_type; pm_flags=$row.pm_flags
        enemies=@($row.enemies | Sort-Object id); movers=@($row.movers | Sort-Object id)
        projectiles=@($row.projectiles | Sort-Object id)
    }
    $bytes = [Text.Encoding]::UTF8.GetBytes(($state | ConvertTo-Json -Compress -Depth 14))
    [Convert]::ToHexString([Security.Cryptography.SHA256]::HashData($bytes))
}
function Get-ContinuationDigest($path, $generation) {
    # Snapshot entity order can change across clients. Compare by entity ID.
    $hash = [Security.Cryptography.IncrementalHash]::CreateHash([Security.Cryptography.HashAlgorithmName]::SHA256)
    try {
        $receipts = [Collections.Generic.HashSet[string]]::new()
        if ($Lockstep) {
            # The server may finish an extra step after the last observation.
            # Require both receipts for each interval actually compared.
            # Start-Process holds a writable handle while q2ded is running.
            foreach ($eventLine in (Get-Content -LiteralPath "$out/server.log")) {
                if ($eventLine -match "^sv_test_step version=1 phase=(begin|end) spawncount=$generation frame=(\d+) seq=(\d+) actor=(\d+)$") {
                    if (!$receipts.Add(($Matches[1..4] -join '/'))) { throw 'Duplicate native step' }
                }
            }
        }
        $expectedFrame = 1
        foreach ($line in [IO.File]::ReadLines($path)) {
            $row = $line | ConvertFrom-Json
            if ($Lockstep) {
                if ($row.spawncount -ne $generation -or $row.frame -ne $expectedFrame) { throw 'Gap or map change in single-map lockstep replay' }
                $expectedFrame++
                if ($row.episode_frame -lt $ResumeFrames) {
                    $suffix = "$($row.client_sequence)/$($row.self_entity)"
                    if (!$receipts.Contains("begin/$($row.frame)/$suffix") -or !$receipts.Contains("end/$expectedFrame/$suffix")) {
                        throw "Missing native command acknowledgement at frame $($row.frame)"
                    }
                }
            }
            $state = [ordered]@{
                map=$row.map; frame=$row.frame; position=$row.self; health=$row.health
                armor=$row.armor; ammo=$row.ammo; weapon=$row.weapon; command=$row.sent_command
                inventory_known=$row.inventory_known; inventory=@($row.inventory | Sort-Object id)
                enemies=@($row.enemies | Sort-Object id); movers=@($row.movers | Sort-Object id)
            }
            $hash.AppendData([Text.Encoding]::UTF8.GetBytes(($state | ConvertTo-Json -Compress -Depth 14)))
        }
        [Convert]::ToHexString($hash.GetHashAndReset())
    } finally { $hash.Dispose() }
}
$previousPassword = $env:Q2COOPBOT_TEST_RCON
$server = $bot = $null
Push-Location $root
try {
    $clientOptions = @{}
    if ($CampaignProfile) {
        if ($PSVersionTable.PSVersion -lt [version]'7.4') { throw 'CampaignProfile requires PowerShell 7.4 or newer' }
        $clientOptions.Environment = $features
    }
    New-Item -ItemType Directory -Path "$runtime/baseq2/maps" | Out-Null
    & {
        param($destination,$assets,$engine)
        . "$PSScriptRoot/prepare_runtime.ps1" -FunctionsOnly
        foreach ($binary in 'q2ded.exe','baseq2/game.dll') {
            Install-RuntimeImmutable "$engine/$binary" "$destination/$binary"
        }
        foreach ($pak in 'pak0.pak','pak1.pak','pak2.pak') {
            if (Test-Path "$assets/$pak") {
                Install-RuntimePak "$assets/$pak" "$destination/baseq2/$pak" (Join-Path (Split-Path $PSScriptRoot -Parent) 'workspace/build/runtime-paks')
            }
        }
    } $runtime "$root/workspace/runtime/q2go/baseq2" "$root/../yquake2/build/codex-speed-test/release"
    foreach ($map in ($Route | Sort-Object -Unique)) {
        # The checkpoint manifest requires regular files, including AAS.
        [IO.File]::Copy("$root/workspace/runtime/q2go/baseq2/maps/$map.aas", "$runtime/baseq2/maps/$map.aas")
    }
    go build -o $client ./cmd/q2coopbot
    if ($LASTEXITCODE) { throw 'Client build failed' }
    go build -o $tool ./cmd/q2checkpoint
    if ($LASTEXITCODE) { throw 'Checkpoint build failed' }
    $report.client_sha256 = (Get-FileHash $client).Hash
    $env:Q2COOPBOT_TEST_RCON = [guid]::NewGuid().ToString('N')
    $entry = $Route[0]
    if ($StartSpot) { $entry += '$' + $StartSpot }
    $startup = @('set g_test_checkpoint_state 1')
    # The checkpoint tool arms lockstep before loading. The source
    # must allow safety-stop packets during long navigation computations.
    $startup += 'map "' + $entry + '"'
    $startup | Set-Content -Encoding ascii -LiteralPath "$runtime/baseq2/entry.cfg"
    $serverArgs = "-portable +set ip 127.0.0.1 +set noipx 1 +set dedicated 1 +set coop 1 +set deathmatch 0 +set cheats 1 +set maxclients 4 +set port $Port +set timescale 2 +set skill 1 +set rcon_password $env:Q2COOPBOT_TEST_RCON +set sv_harness_instance $instance +set sv_test_unlimited_loopback 1 +set g_test_damage 1 +set g_test_seed $Seed +exec entry.cfg"
    $server = Start-Process "$runtime/q2ded.exe" -ArgumentList $serverArgs -WorkingDirectory $runtime -WindowStyle Hidden -PassThru `
        -RedirectStandardOutput "$out/server.log" -RedirectStandardError "$out/server.err"
    $deadline = (Get-Date).AddSeconds(15)
    do {
        Start-Sleep -Milliseconds 100
        if ($server.HasExited -or (Get-Date) -gt $deadline) { throw 'Server startup failed' }
    } until (Get-NetUDPEndpoint -OwningProcess $server.Id -LocalPort $Port -ErrorAction SilentlyContinue)
    if (Get-NetUDPEndpoint -OwningProcess $server.Id | Where-Object LocalAddress -NotIn '127.0.0.1','::1') { throw 'Server not loopback' }
    $trace = "$out/source.jsonl"
    $cfg = @{
        server=@{host='127.0.0.1'; port=$Port}
        client=@{name='U1'; game_dir="$runtime/baseq2"}
        combat=@{mode='learned'; provider_file=$Weights; checked_wall_slide=$true; execution_contract='stock_weapons_fire_v1'}
        run=@{mode='campaign'; duration="$($CaptureSeconds+20)s"; game_frames=20*($CaptureSeconds+20); frame_paced=$true; campaign_route=$Route}
        output=@{trace_jsonl=$trace; combat_capture=$true; record_demo=$false; campaign_compact=(!$FullSourceTrace)
            navigation_trace=[bool]($NavigationTrace -and !$FullSourceTrace); stop_file="$out/stop-source"}
        test=@{campaign_checkpoint_diagnostic=$true; checkpoint_control="$out/source-control.json"; hold_position_map=$CaptureMap; campaign_capture_window=$window}
    }
    if ($prior) {
        $capture = Get-Content -LiteralPath "$package/sidecar/U1.json" -Raw | ConvertFrom-Json
        if ($capture.id -ne $prior.capture.id -or $capture.frame -ne $prior.capture.frame -or
            $capture.planner.map -ne $CaptureMap -or [int]$capture.planner.campaign.route_index -ne $index) {
            throw 'Mismatched checkpoint and report'
        }
        $report.capture = $capture
        $report.loadout = $prior.loadout
        $report.source_world_sha256 = $prior.source_world_sha256
        $trace = "$ResumeFrom/source.jsonl"
    } else {
        $bot = Start-SnapshotClient $cfg 'source'
        $deadline = (Get-Date).AddSeconds($CaptureSeconds)
        $anchor = $null
        $lastFresh = Get-Date
        $lastObserved = ''
        do {
            Start-Sleep -Milliseconds 100
            if ($bot.HasExited -or (Get-Date) -gt $deadline) { throw 'No capture window reached' }
            if ($server.HasExited) { throw 'Server exited before capture' }
            if (Test-Path $trace) {
                foreach ($line in Get-Content -LiteralPath $trace -Tail 3) {
                    try { $anchor = $line | ConvertFrom-Json -ErrorAction Stop } catch { continue }
                }
            }
            $observed = "$($anchor.spawncount)/$($anchor.frame)"
            if ($observed -ne $lastObserved) {
                $lastObserved = $observed
                $lastFresh = Get-Date
            } elseif (((Get-Date) - $lastFresh).TotalSeconds -gt 30) {
                throw "No fresh server frame for 30 seconds at $observed"
            }
            if ($anchor.campaign.route_index -gt $index) {
                throw "Capture visit $index ended before the requested condition was reached"
            }
        } until ($anchor.map -eq $CaptureMap -and ($anchor.on_ground -or $Milestone -eq 'jail1_turbine') -and $anchor.health -gt 0 -and
                 $anchor.frame -ge 12 -and $anchor.arbitration.move_source -eq 'test_hold' -and
                 [int]$anchor.campaign.route_index -eq $index)
        $report.barrier_lead_frames = $BarrierLeadFrames
        $barrier = @{id=$instance;map=$CaptureMap;generation=$anchor.spawncount;frame=([int]$anchor.frame+$BarrierLeadFrames);controls=@($cfg.test.checkpoint_control)}
        $save = Invoke-SnapshotOperation save @{barrier=$barrier} save
        $capture = Get-Content "$package/sidecar/U1.json" -Raw | ConvertFrom-Json
        if (!$save.barrier_verified -or $capture.frame -ne $barrier.frame -or $capture.planner.map -ne $CaptureMap -or
            [int]$capture.planner.campaign.route_index -ne $index -or $capture.planner.campaign.destination -ne $Route[$index+1]) {
            throw 'Native save or campaign objective mismatch'
        }
        if ($capture.frame -lt $CaptureFromFrame -or $capture.health -le 0) { throw 'Invalid capture frame or health' }
        if ([bool]$capture.planner.turbine_swim -ne ($Milestone -eq 'jail1_turbine')) { throw 'Unexpected checkpoint movement mode' }
        $report.capture = $capture
        if (!$bot.HasExited) {
            [IO.File]::WriteAllText($cfg.output.stop_file, 'captured')
            if (!$bot.WaitForExit(3000)) { $bot.Kill(); $bot.WaitForExit(); $report.source_forced_stop=$true }
        }
    }
    if (!$report.source_world_sha256) {
        $savedRow = Get-Content -LiteralPath $trace -Tail 64 | ForEach-Object {
            try { $row = $_ | ConvertFrom-Json -ErrorAction Stop } catch { return }
            if ($row.frame -eq $capture.frame -and $row.spawncount -eq $capture.generation) { $row }
        } | Select-Object -First 1
        $report.loadout = Get-LoadoutSignature $savedRow
        $report.source_world_sha256 = Get-WorldSignature $savedRow
    }
    foreach ($n in 1..$Replays) {
        $cfg.output.Remove('stop_file')
        $cfg.output.campaign_compact = [bool]($CompactReplays -or $NavigationTrace)
        $cfg.output.navigation_trace = [bool]$NavigationTrace
        $elapsed = [Diagnostics.Stopwatch]::StartNew()
        $load = Invoke-SnapshotOperation load @{bind_participants=$true;hold_after_load=$true;campaign_lockstep=[bool]$Lockstep} "load-$n"
        $report.last_load = $load
        if (!$load.rng_restored -or !$load.world_unadvanced) { throw "Missing native RNG or clock receipt $n" }
        $control = "$out/control-$n.json"
        $cfg.test = @{campaign_checkpoint_diagnostic=$true; checkpoint_control=$control; checkpoint_restore=$package; checkpoint_mode='resume'}
        $cfg.test.synchronous = [bool]$Lockstep
        $cfg.run.game_frames = $ResumeFrames
        $cfg.run.duration = "$([int]($ResumeFrames/10)+15)s"
        $cfg.output.trace_jsonl = "$out/resume-$n.jsonl"
        $bot = Start-SnapshotClient $cfg "resume-$n"
        $deadline = (Get-Date).AddSeconds(15)
        while (!(Test-Path "$control.restored.json")) {
            if ($bot.HasExited -or (Get-Date) -gt $deadline) { throw "Missing restore receipt $n" }
            Start-Sleep -Milliseconds 50
        }
        $receipt = Get-Content "$control.restored.json" -Raw | ConvertFrom-Json
        if ($receipt.frame -ne $load.load_anchor.frame -or $receipt.generation -ne $load.load_anchor.generation -or
            $receipt.generation -eq $capture.generation -or $receipt.source_frame -ne $capture.frame -or
            $receipt.planner.map -ne $CaptureMap -or [int]$receipt.planner.campaign.route_index -ne $index -or
            $receipt.planner.campaign.destination -ne $Route[$index+1]) { throw "Restore identity mismatch $n" }
        if (($receipt.planner.campaign.traversal | ConvertTo-Json -Compress -Depth 10) -cne
            ($capture.planner.campaign.traversal | ConvertTo-Json -Compress -Depth 10)) { throw "Traversal memory mismatch $n" }
        $release = @{id=$load.load_anchor.id;map=$CaptureMap;frame=$receipt.frame;generation=$receipt.generation;controls=@($control)}
        $released = Invoke-SnapshotOperation release @{release=$release; notify_campaign_resume=[bool]$Lockstep} "release-$n"
        if (!$released.barrier_verified) { throw "Unverified native barrier release $n" }
        if (!$bot.WaitForExit(($ResumeFrames*100)+20000) -or $bot.ExitCode) { throw "Continuation failed $n" }
        $first = Get-Content $cfg.output.trace_jsonl -First 1 | ConvertFrom-Json
        $last = Get-Content $cfg.output.trace_jsonl -Tail 1 | ConvertFrom-Json
        $report.restored_world_sha256 = Get-WorldSignature $first
        if ([bool]$receipt.planner.turbine_swim -ne [bool]$capture.planner.turbine_swim) { throw 'Restore movement mode mismatch' }
        if ($report.restored_world_sha256 -cne $report.source_world_sha256) {
            throw "Restored observations differ from saved world $n"
        }
        if ($first.map -ne $CaptureMap -or $first.health -ne $capture.health -or
            $first.spawncount -ne $receipt.generation -or $first.frame -ne $receipt.frame -or
            (Get-LoadoutSignature $first) -ne $report.loadout -or
            ($first.self -join ',') -ne ($capture.self -join ',')) {
            throw "Restored player state mismatch $n"
        }
        if ($last.episode_frame -lt $ResumeFrames) {
            $reason = Get-Content -LiteralPath "$out/server.log" -Tail 100 |
                Where-Object { $_ -match '^(Lockstep |ERROR:|Server fatal error|Changing map|Game over)' } | Select-Object -Last 1
            throw "Short continuation $n on $($last.map) at frame $($last.frame), $($last.episode_frame) of $ResumeFrames intervals. $reason"
        }
        $report.continuations += @{generation=$receipt.generation; frames=$last.episode_frame; start=$first.self; replay_seconds=[Math]::Round($elapsed.Elapsed.TotalSeconds,3)
            trace_sha256=(Get-ContinuationDigest $cfg.output.trace_jsonl $receipt.generation)
            verified_steps=$(if ($Lockstep) { $ResumeFrames } else { $null })
            health=$first.health; last_map=$last.map; end=$last.self; end_health=$last.health}
    }
    $report.matching_end_states = @($report.continuations | ForEach-Object {
        @($_.last_map,$_.end_health,($_.end -join ',')) -join '|'
    } | Sort-Object -Unique).Count -eq 1
    if ($Replays -gt 1) {
        $report.matching_observations_and_commands = @($report.continuations.trace_sha256 | Sort-Object -Unique).Count -eq 1
    }
    $report.accepted = $true
} catch {
    $report.error = $_.Exception.Message
    throw
} finally {
    foreach ($proc in @($bot,$server)) {
        if ($null -ne $proc -and !$proc.HasExited) { $proc.Kill(); $proc.WaitForExit() }
    }
    $env:Q2COOPBOT_TEST_RCON = $previousPassword
    $report | ConvertTo-Json -Depth 14 | Set-Content -LiteralPath "$out/report.json" -Encoding utf8
    Pop-Location
}
