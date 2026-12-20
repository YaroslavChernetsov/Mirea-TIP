$ErrorActionPreference = 'Stop'
if (!$env:PORT) { $env:PORT = '8080' }
$api = "http://127.0.0.1:$env:PORT"
go build -o load.exe ./cmd/load
if ($LASTEXITCODE) { throw 'build failed' }
foreach ($mode in 'slow','fast') {
    curl.exe --max-time 25 -fsS "$api/work?mode=$mode"
    if ($LASTEXITCODE) { throw "start the API first" }
    $load = Start-Process -FilePath "$PWD/load.exe" -ArgumentList "-mode=$mode -duration=10s" -NoNewWindow -PassThru
    Start-Sleep -Milliseconds 500
    curl.exe --max-time 25 -fsS "$api/debug/pprof/profile?seconds=6" -o "$mode.pprof"
    if ($LASTEXITCODE) { throw 'CPU profile failed' }
    foreach ($kind in 'heap','goroutine','block','mutex') {
        curl.exe --max-time 25 -fsS "$api/debug/pprof/$kind" -o "$mode-$kind.pprof"
        if ($LASTEXITCODE) { throw $kind }
    }
    $load.WaitForExit()
    if ($load.ExitCode) { throw 'load failed' }
    go tool pprof -top -nodecount=6 "$mode.pprof"
}
go run ./cmd/timer
go test "-bench=." -benchmem ./internal/work
