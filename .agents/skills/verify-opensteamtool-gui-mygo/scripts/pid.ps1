param([Parameter(Mandatory)][string]$ExePath)
Get-CimInstance Win32_Process -Filter "Name='opensteamtool-gui-mygo.exe'" |
  Where-Object { $_.ExecutablePath -eq $ExePath } |
  ForEach-Object { $_.ProcessId }
