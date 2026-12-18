param([string]$Executable = (Join-Path $PSScriptRoot '../dist/portable/IranDirectManager.exe'))
$ErrorActionPreference = 'Stop'
$executablePath = (Resolve-Path -LiteralPath $Executable).Path
if (!(Test-Path -LiteralPath (Join-Path (Split-Path -Parent $executablePath) 'portable.flag'))) {
    throw 'The smoke test requires the portable build.'
}
$scratch = Join-Path ([IO.Path]::GetTempPath()) ('idm-smoke-' + [guid]::NewGuid().ToString('N'))
New-Item -ItemType Directory -Path $scratch | Out-Null
$inspect = Join-Path $scratch 'inspect.ps1'
@'
param([long]$Window)
Add-Type -AssemblyName UIAutomationClient
Add-Type -AssemblyName UIAutomationTypes
$root = [System.Windows.Automation.AutomationElement]::FromHandle([IntPtr]$Window)
$condition = [System.Windows.Automation.PropertyCondition]::new(
    [System.Windows.Automation.AutomationElement]::NameProperty, 'Routing engine offline'
)
$element = $root.FindFirst([System.Windows.Automation.TreeScope]::Descendants, $condition)
if ($null -eq $element) {
    $names = $root.FindAll([System.Windows.Automation.TreeScope]::Descendants, [System.Windows.Automation.Condition]::TrueCondition) |
        ForEach-Object { $_.Current.Name } | Where-Object { $_ } | Select-Object -First 16
    $names -join ', '
    exit 1
}
Write-Output 'Verified the offline dashboard in the Windows accessibility tree.'
'@ | Set-Content -Encoding utf8 -LiteralPath $inspect
$desktop = Start-Process -FilePath $executablePath -PassThru -Environment @{ APPDATA = $scratch }
try {
    $deadline = (Get-Date).AddSeconds(30)
    do {
        Start-Sleep -Milliseconds 300
        $desktop.Refresh()
        if ($desktop.HasExited) { throw "Desktop exited before showing a window ($($desktop.ExitCode))." }
    } until ($desktop.MainWindowHandle -ne [IntPtr]::Zero -or (Get-Date) -ge $deadline)
    if ($desktop.MainWindowHandle -eq [IntPtr]::Zero -or $desktop.MainWindowTitle -ne 'Iran Direct Manager') {
        throw 'The desktop did not open its main window.'
    }
    do {
        $result = & powershell.exe -NoProfile -File $inspect -Window ($desktop.MainWindowHandle.ToInt64())
        if (!$LASTEXITCODE) {
            $result
            break
        }
        Start-Sleep -Milliseconds 500
    } until ((Get-Date) -ge $deadline)
    if ($LASTEXITCODE) { throw "The desktop opened, but the offline dashboard was not observed. $result" }
} finally {
    if (!$desktop.HasExited) {
        [void]$desktop.CloseMainWindow()
        if (!$desktop.WaitForExit(5000)) { Stop-Process -Id $desktop.Id }
    }
}
