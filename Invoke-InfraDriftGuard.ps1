param([string]$Mode = "all", [switch]$Json)
$argsList = @("run", ".\cmd\main.go", "-mode", $Mode)
if ($Json) { $argsList += "-json" }
& go @argsList
