; Makes the Windows installer. It installs for one user, so it needs no administrator.
; makensis -DVERSION=0.1.0 -DEXE=path\devroom.exe -DOUT=path\DevroomSetup.exe devroom.nsi
Unicode true
!include "MUI2.nsh"
!include "FileFunc.nsh"
!define KEY "Software\Microsoft\Windows\CurrentVersion\Uninstall\Devroom"

Name "Devroom"
OutFile "${OUT}"
InstallDir "$LOCALAPPDATA\Programs\Devroom"
InstallDirRegKey HKCU "${KEY}" "InstallLocation"
RequestExecutionLevel user
SetCompressor /SOLID lzma
VIProductVersion "${VERSION}.0"
VIAddVersionKey "ProductName" "Devroom"
VIAddVersionKey "FileDescription" "Devroom Setup"
VIAddVersionKey "FileVersion" "${VERSION}"
VIAddVersionKey "LegalCopyright" "MIT License"

!define MUI_ICON "devroom.ico"
!define MUI_UNICON "devroom.ico"
!define MUI_FINISHPAGE_RUN "$INSTDIR\devroom.exe"
!define MUI_FINISHPAGE_RUN_TEXT "Open Devroom"
!insertmacro MUI_PAGE_LICENSE "..\..\LICENSE"
!insertmacro MUI_PAGE_DIRECTORY
!insertmacro MUI_PAGE_INSTFILES
!insertmacro MUI_PAGE_FINISH
!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES
!insertmacro MUI_LANGUAGE "English"

; Path adds or removes the folder in the PATH of this user. The folder goes in
; an environment variable, so its name cannot change the command.
!macro Path CODE
  System::Call 'kernel32::SetEnvironmentVariable(t "DEVROOM_DIR", t "$INSTDIR")'
  nsExec::Exec `powershell -NoProfile -ExecutionPolicy Bypass -Command "$$d=$$env:DEVROOM_DIR; $$p=@([Environment]::GetEnvironmentVariable('Path','User') -split ';' | Where-Object { $$_ -and $$_ -ne $$d }); ${CODE} [Environment]::SetEnvironmentVariable('Path',($$p -join ';'),'User')"`
  Pop $0
!macroend

Section
  ; A version that runs now cannot be replaced.
  IfFileExists "$INSTDIR\devroom.exe" 0 +6
    nsExec::Exec '"$INSTDIR\devroom.exe" stop'
    Pop $0
    nsExec::Exec 'taskkill /F /IM devroom.exe'
    Pop $0
    Sleep 500
  SetOutPath "$INSTDIR"
  File "/oname=devroom.exe" "${EXE}"
  File "/oname=LICENSE.txt" "..\..\LICENSE"
  CreateShortcut "$SMPROGRAMS\Devroom.lnk" "$INSTDIR\devroom.exe" "" "$INSTDIR\devroom.exe" 0
  !insertmacro Path "$$p+=$$d;"
  WriteUninstaller "$INSTDIR\uninstall.exe"
  WriteRegStr HKCU "${KEY}" "DisplayName" "Devroom"
  WriteRegStr HKCU "${KEY}" "DisplayVersion" "${VERSION}"
  WriteRegStr HKCU "${KEY}" "DisplayIcon" "$INSTDIR\devroom.exe"
  WriteRegStr HKCU "${KEY}" "Publisher" "Manas-Sehgxl"
  WriteRegStr HKCU "${KEY}" "URLInfoAbout" "https://github.com/Manas-Sehgxl/devroom"
  WriteRegStr HKCU "${KEY}" "InstallLocation" "$INSTDIR"
  WriteRegStr HKCU "${KEY}" "UninstallString" '"$INSTDIR\uninstall.exe"'
  WriteRegStr HKCU "${KEY}" "QuietUninstallString" '"$INSTDIR\uninstall.exe" /S'
  WriteRegDWORD HKCU "${KEY}" "NoModify" 1
  WriteRegDWORD HKCU "${KEY}" "NoRepair" 1
  ${GetSize} "$INSTDIR" "/S=0K" $0 $1 $2
  WriteRegDWORD HKCU "${KEY}" "EstimatedSize" $0
SectionEnd

; Settings, comments and saved files stay in %AppData%\devroom.
Section "Uninstall"
  nsExec::Exec '"$INSTDIR\devroom.exe" stop'
  Pop $0
  nsExec::Exec 'taskkill /F /IM devroom.exe'
  Pop $0
  Sleep 500
  !insertmacro Path ""
  Delete "$INSTDIR\devroom.exe"
  Delete "$INSTDIR\LICENSE.txt"
  Delete "$INSTDIR\uninstall.exe"
  RMDir "$INSTDIR"
  Delete "$SMPROGRAMS\Devroom.lnk"
  DeleteRegKey HKCU "${KEY}"
SectionEnd
