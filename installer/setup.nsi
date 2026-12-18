Unicode true
!include "MUI2.nsh"
!include "WinVer.nsh"
!include "x64.nsh"
Name "Iran Direct Manager"
OutFile "..\dist\IranDirectManager-Setup-x64.exe"
InstallDir "$PROGRAMFILES64\Iran Direct Manager"
RequestExecutionLevel admin
SetCompressor /SOLID lzma
!define UninstallKey "SOFTWARE\Microsoft\Windows\CurrentVersion\Uninstall\IranDirectManager"
!define WebViewKey "SOFTWARE\Microsoft\EdgeUpdate\Clients\{F3017226-FE2A-4295-8BDF-00C3A9A7E4C5}"

!macro Documentation operation
  !insertmacro ${operation} "API.md"
  !insertmacro ${operation} "ARCHITECTURE.md"
  !insertmacro ${operation} "COUNTRY-ROUTING.md"
  !insertmacro ${operation} "DEVELOPMENT.md"
  !insertmacro ${operation} "DNS.md"
  !insertmacro ${operation} "DOMAIN-ROUTING.md"
  !insertmacro ${operation} "IMPLEMENTATION-REPORT.md"
  !insertmacro ${operation} "INSTALLATION.md"
  !insertmacro ${operation} "IP-ROUTING.md"
  !insertmacro ${operation} "NETWORK-ENGINE.md"
  !insertmacro ${operation} "RELEASE-CHECKLIST.md"
  !insertmacro ${operation} "ROUTING-RULES.md"
  !insertmacro ${operation} "SECURITY.md"
  !insertmacro ${operation} "TROUBLESHOOTING.md"
  !insertmacro ${operation} "WINDOWS-SERVICE.md"
  !insertmacro ${operation} "WIREGUARD-INTEGRATION.md"
  !insertmacro ${operation} "examples.json"
  !insertmacro ${operation} "openapi.json"
!macroend
!macro InstallDoc filename
  File "..\docs\${filename}"
!macroend
!macro RemoveDoc filename
  Delete "$INSTDIR\docs\${filename}"
!macroend

!insertmacro MUI_PAGE_WELCOME
!insertmacro MUI_PAGE_INSTFILES
!insertmacro MUI_PAGE_FINISH
!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES
!insertmacro MUI_LANGUAGE "English"

Function .onInit
  ${IfNot} ${AtLeastWin10}
    MessageBox MB_ICONSTOP "Windows 10 or later is required."
    Abort
  ${EndIf}
  ${IfNot} ${IsNativeAMD64}
    MessageBox MB_ICONSTOP "An x64 edition of Windows is required."
    Abort
  ${EndIf}
  SetRegView 64
  ReadRegStr $0 HKLM "${UninstallKey}" "UninstallString"
  ${If} $0 != ""
    MessageBox MB_ICONSTOP "Uninstall the existing version first. The uninstaller preserves your data."
    Abort
  ${EndIf}
  IfFileExists "$INSTDIR\*.*" 0 done
    MessageBox MB_ICONSTOP "The application directory already exists. Move it before installing."
    Abort
  done:
FunctionEnd

Section "Iran Direct Manager"
  SetRegView 32
  ReadRegStr $0 HKLM "${WebViewKey}" "pv"
  ${If} $0 == ""
  ${OrIf} $0 == "0.0.0.0"
    InitPluginsDir
    SetOutPath "$PLUGINSDIR"
    File "..\dist\prerequisites\MicrosoftEdgeWebview2Setup.exe"
    ExecWait '"$PLUGINSDIR\MicrosoftEdgeWebview2Setup.exe" /silent /install' $1
    ${If} $1 != 0
      MessageBox MB_ICONSTOP "Microsoft WebView2 Runtime installation failed."
      SetErrorLevel 1
      Abort
    ${EndIf}
  ${EndIf}
  SetRegView 64
  SetOutPath "$INSTDIR"
  File "..\dist\staging\IranDirectManager.exe"
  File "..\dist\staging\IranDirectManagerService.exe"
  File "..\dist\staging\wintun.dll"
  File "..\dist\staging\Wintun-LICENSE.txt"
  File "..\LICENSE"
  File "..\NOTICE.md"
  File "..\README.md"
  SetOutPath "$INSTDIR\docs"
  !insertmacro Documentation InstallDoc
  SetOutPath "$INSTDIR"
  WriteUninstaller "$INSTDIR\Uninstall.exe"
  ExecWait '"$INSTDIR\IranDirectManagerService.exe" --install' $0
  ${If} $0 != 0
    Delete "$INSTDIR\IranDirectManager.exe"
    Delete "$INSTDIR\IranDirectManagerService.exe"
    Delete "$INSTDIR\wintun.dll"
    Delete "$INSTDIR\Wintun-LICENSE.txt"
    Delete "$INSTDIR\LICENSE"
    Delete "$INSTDIR\NOTICE.md"
    Delete "$INSTDIR\README.md"
    Delete "$INSTDIR\Uninstall.exe"
    !insertmacro Documentation RemoveDoc
    RMDir "$INSTDIR\docs"
    RMDir "$INSTDIR"
    MessageBox MB_ICONSTOP "The routing service could not be installed."
    SetErrorLevel 1
    Abort
  ${EndIf}
  SetShellVarContext all
  CreateDirectory "$SMPROGRAMS\Iran Direct Manager"
  CreateShortCut "$SMPROGRAMS\Iran Direct Manager\Iran Direct Manager.lnk" "$INSTDIR\IranDirectManager.exe"
  CreateShortCut "$SMPROGRAMS\Iran Direct Manager\Uninstall.lnk" "$INSTDIR\Uninstall.exe"
  WriteRegStr HKLM "${UninstallKey}" "DisplayName" "Iran Direct Manager"
  WriteRegStr HKLM "${UninstallKey}" "DisplayVersion" "0.1.0"
  WriteRegStr HKLM "${UninstallKey}" "InstallLocation" "$INSTDIR"
  WriteRegStr HKLM "${UninstallKey}" "UninstallString" '"$INSTDIR\Uninstall.exe"'
  WriteRegDWORD HKLM "${UninstallKey}" "NoModify" 1
  WriteRegDWORD HKLM "${UninstallKey}" "NoRepair" 1
SectionEnd

Section "Uninstall"
  SetRegView 64
  SetShellVarContext all
  ExecWait '"$INSTDIR\IranDirectManagerService.exe" --uninstall' $0
  ${If} $0 != 0
    MessageBox MB_ICONSTOP "Windows could not stop and remove the routing service."
    SetErrorLevel 1
    Abort
  ${EndIf}
  DeleteRegKey HKLM "${UninstallKey}"
  Delete "$SMPROGRAMS\Iran Direct Manager\Iran Direct Manager.lnk"
  Delete "$SMPROGRAMS\Iran Direct Manager\Uninstall.lnk"
  RMDir "$SMPROGRAMS\Iran Direct Manager"
  Delete /REBOOTOK "$INSTDIR\IranDirectManager.exe"
  Delete /REBOOTOK "$INSTDIR\IranDirectManagerService.exe"
  Delete /REBOOTOK "$INSTDIR\wintun.dll"
  Delete "$INSTDIR\Wintun-LICENSE.txt"
  Delete "$INSTDIR\LICENSE"
  Delete "$INSTDIR\NOTICE.md"
  Delete "$INSTDIR\README.md"
  Delete /REBOOTOK "$INSTDIR\Uninstall.exe"
  !insertmacro Documentation RemoveDoc
  RMDir "$INSTDIR\docs"
  RMDir /REBOOTOK "$INSTDIR"
SectionEnd
