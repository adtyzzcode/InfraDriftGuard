param([string]$Mode = "all", [switch]$Json)
$cmd = "cd /mnt/c/Users/Lenovo/Projects/InfraDriftGuard && go run ./cmd/main.go -mode $Mode"
if ($Json) { $cmd += " -json" }
wsl bash -lc $cmd
