# Ativa as ferramentas somente no processo atual do PowerShell.
$tools = Join-Path (Split-Path $PSScriptRoot -Parent) '.tools'
$env:GOTOOLCHAIN = 'go1.26.12'
$jdk = Get-ChildItem "$tools\java\jdk-25*" -Directory -ErrorAction SilentlyContinue |
  Sort-Object LastWriteTime -Descending | Select-Object -First 1
if ($jdk) {
  $env:JAVA_HOME = $jdk.FullName
}
$dirs = @("$tools\bin")
if ($env:JAVA_HOME) {
  $dirs += "$env:JAVA_HOME\bin"
}
foreach ($dir in $dirs) {
  if ((Test-Path -LiteralPath $dir) -and ($env:Path -split ';' -notcontains $dir)) {
    $env:Path = "$dir;$env:Path"
  }
}
