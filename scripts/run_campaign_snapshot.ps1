#requires -Version 7.0
# Diagnostic only. Hold on the first visit to CaptureMap, save once, then
# start a fresh U1 client for each continuation from the same native package.
[CmdletBinding()]
param(
    [Parameter(Mandatory)][string]$Weights,
    [string[]]$Route = @('base1','base2','base3'),
    [string]$CaptureMap = 'base1',
    [ValidateRange(1024,65535)][int]$Port = 31840,
    [ValidateRange(0,2147483647)][int]$Seed = 103,
    [ValidateRange(10,3600)][int]$CaptureSeconds = 120,
    [ValidateRange(20,3000)][int]$ResumeFrames = 100,
    [ValidateRange(1,20)][int]$Replays = 2
)
$ErrorActionPreference = 'Stop'
$root = Split-Path $PSScriptRoot -Parent
$index = [Array]::IndexOf($Route,$CaptureMap)
if ($index -lt 0 -or $index -ge $Route.Length-1) { throw 'CaptureMap must have a next map' }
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
$client = Join-Path $out 'q2coopbot.exe'
$tool = Join-Path $out 'q2checkpoint.exe'
$instance = [guid]::NewGuid().ToString('N')
$report = [ordered]@{
    diagnostic_only=$true; accepted=$false; seed=$Seed; route=$Route; capture_map=$CaptureMap
    resume_frames=$ResumeFrames; continuations=@(); weights_sha256=(Get-FileHash $Weights).Hash
    stall_recovery=($env:Q2_CAMPAIGN_STALL_RECOVERY -eq '1')
}
function Start-SnapshotClient($config, $label) {
    $file = Join-Path $out "$label.json"
    $config | ConvertTo-Json -Depth 10 | Set-Content -LiteralPath $file -Encoding utf8
    Start-Process $client -ArgumentList "--config `"$file`"" -WindowStyle Hidden -PassThru `
        -RedirectStandardOutput (Join-Path $out "$label.log") -RedirectStandardError (Join-Path $out "$label.err")
}
function Invoke-SnapshotOperation($action,$extra,$label) {
    $op = @{version=1; action=$action; server="127.0.0.1:$Port"; instance=$instance
            runtime_root=$runtime; checkpoint_dir=$package; timeout_ms=10000} + $extra
    $path = Join-Path $out "$label.json"
    $op | ConvertTo-Json -Depth 8 | Set-Content -LiteralPath $path -Encoding utf8
    $result = & $tool --config $path 2> (Join-Path $out "$label.err")
    if ($LASTEXITCODE) { throw "Checkpoint $action failed, see $label.err" }
    $result | ConvertFrom-Json
}
function Get-LoadoutSignature($row) {
    if (!$row.inventory_known) { throw 'No inventory observation at checkpoint' }
    @($row.armor, $row.ammo, $row.weapon, ($row.inventory | Sort-Object id | ConvertTo-Json -Compress)) -join '|'
}
$previousPassword = $env:Q2COOPBOT_TEST_RCON
$server = $bot = $null
Push-Location $root
try {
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
    $serverArgs = "-portable +set ip 127.0.0.1 +set noipx 1 +set dedicated 1 +set coop 1 +set deathmatch 0 +set cheats 1 +set maxclients 4 +set port $Port +set timescale 2 +set skill 1 +set rcon_password $env:Q2COOPBOT_TEST_RCON +set sv_harness_instance $instance +set sv_test_unlimited_loopback 1 +set g_test_damage 1 +set g_test_seed $Seed +map $($Route[0])"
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
        output=@{trace_jsonl=$trace; combat_capture=$true; record_demo=$false}
        test=@{campaign_checkpoint_diagnostic=$true; checkpoint_control="$out/source-control.json"; hold_position_map=$CaptureMap}
    }
    $bot = Start-SnapshotClient $cfg 'source'
    $deadline = (Get-Date).AddSeconds($CaptureSeconds)
    $anchor = $null
    do {
        Start-Sleep -Milliseconds 100
        if ($bot.HasExited -or (Get-Date) -gt $deadline) { throw 'No capture window reached' }
        if (Test-Path $trace) {
            foreach ($line in Get-Content -LiteralPath $trace -Tail 3) {
                try { $anchor = $line | ConvertFrom-Json -ErrorAction Stop } catch { continue }
            }
        }
    } until ($anchor.map -eq $CaptureMap -and $anchor.on_ground -and $anchor.health -gt 0 -and
             $anchor.frame -ge 12 -and $anchor.arbitration.move_source -eq 'test_hold' -and
             [int]$anchor.campaign.route_index -eq $index)
    $barrier = @{id=$instance;map=$CaptureMap;generation=$anchor.spawncount;frame=([int]$anchor.frame+30);controls=@($cfg.test.checkpoint_control)}
    $save = Invoke-SnapshotOperation save @{barrier=$barrier} save
    $capture = Get-Content "$package/sidecar/U1.json" -Raw | ConvertFrom-Json
    if (!$save.barrier_verified -or $capture.frame -ne $barrier.frame -or $capture.planner.map -ne $CaptureMap -or
        [int]$capture.planner.campaign.route_index -ne $index -or $capture.planner.campaign.destination -ne $Route[$index+1]) {
        throw 'Native save or campaign objective mismatch'
    }
    $report.capture = $capture
    if (!$bot.HasExited) { $bot.Kill(); $bot.WaitForExit() }
    $savedRow = Get-Content -LiteralPath $trace -Tail 64 | ForEach-Object {
        try { $row = $_ | ConvertFrom-Json -ErrorAction Stop } catch { return }
        if ($row.frame -eq $capture.frame -and $row.spawncount -eq $capture.generation) { $row }
    } | Select-Object -First 1
    $report.loadout = Get-LoadoutSignature $savedRow
    foreach ($n in 1..$Replays) {
        $load = Invoke-SnapshotOperation load @{bind_participants=$true;hold_after_load=$true} "load-$n"
        $control = "$out/control-$n.json"
        $cfg.test = @{campaign_checkpoint_diagnostic=$true; checkpoint_control=$control; checkpoint_restore=$package; checkpoint_mode='resume'}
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
        $release = @{id=$load.load_anchor.id;map=$CaptureMap;frame=$receipt.frame;generation=$receipt.generation;controls=@($control)}
        $null = Invoke-SnapshotOperation release @{release=$release} "release-$n"
        if (!$bot.WaitForExit(($ResumeFrames*100)+20000) -or $bot.ExitCode) { throw "Continuation failed $n" }
        $first = Get-Content $cfg.output.trace_jsonl -First 1 | ConvertFrom-Json
        $last = Get-Content $cfg.output.trace_jsonl -Tail 1 | ConvertFrom-Json
        if ($first.map -ne $CaptureMap -or $first.health -ne $capture.health -or
            $first.spawncount -ne $receipt.generation -or $first.frame -ne $receipt.frame -or
            (Get-LoadoutSignature $first) -ne $report.loadout -or
            ($first.self -join ',') -ne ($capture.self -join ',') -or $last.episode_frame -lt $ResumeFrames) {
            throw "Restored player state or duration mismatch $n"
        }
        $report.continuations += @{generation=$receipt.generation; frames=$last.episode_frame; start=$first.self
            health=$first.health; last_map=$last.map; end=$last.self; end_health=$last.health}
    }
    $report.matching_end_states = @($report.continuations | ForEach-Object {
        @($_.last_map,$_.end_health,($_.end -join ',')) -join '|'
    } | Sort-Object -Unique).Count -eq 1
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
