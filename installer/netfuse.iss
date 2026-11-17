; Inno Setup script for NetFuse (a bug-fixed edition of net-merge). File and command names keep "netfuse". Built by scripts/build.ps1 (needs dist/ filled first):
;   ISCC /DVersion=0.1.0 installer\netfuse.iss
#ifndef Version
  #define Version "0.0.0"
#endif

[Setup]
AppId={{8F2A6C1E-5B3D-4E7A-9C41-2D6B8E0F7A13}
AppName=NetFuse
AppVersion={#Version}
AppVerName=NetFuse {#Version}
AppPublisher=Goutham Josh (original net-merge by Rohit Mahto)
#ifdef RepoUrl
AppPublisherURL={#RepoUrl}
AppSupportURL={#RepoUrl}/issues
AppUpdatesURL={#RepoUrl}/releases
#endif
VersionInfoVersion={#Version}
DefaultDirName={autopf}\NetFuse
DefaultGroupName=NetFuse
DisableProgramGroupPage=yes
; The TUN adapter and routes need admin, and so does writing to Program Files.
PrivilegesRequired=admin
ArchitecturesAllowed=x64compatible
ArchitecturesInstallIn64BitMode=x64compatible
MinVersion=10.0.17763
Compression=lzma2
SolidCompression=yes
WizardStyle=modern
LicenseFile=LICENSE
SourceDir=..
OutputDir=dist
OutputBaseFilename=netfuse-setup-{#Version}
SetupIconFile=dist\netfuse.ico
WizardImageFile=installer\wizard-large.bmp,installer\wizard-large@2x.bmp
WizardSmallImageFile=installer\wizard-small.bmp,installer\wizard-small@2x.bmp
UninstallDisplayIcon={app}\netfuse.ico
CloseApplications=no
; Uninstall removes %LOCALAPPDATA%\netfuse (status/log files) of the user who installed.
UsedUserAreasWarning=no

[Languages]
Name: "english"; MessagesFile: "compiler:Default.isl"

[Tasks]
Name: "autostart"; Description: "Start NetFuse when I sign in (no UAC prompt)"; GroupDescription: "Startup:"; Flags: unchecked
Name: "desktopicon"; Description: "Create a &desktop shortcut"; GroupDescription: "Shortcuts:"; Flags: unchecked

[InstallDelete]
; An upgrade over net-merge installs into the same folder (same AppId): remove its old program files.
Type: files; Name: "{app}\net-merge.exe"
Type: files; Name: "{app}\net-merge-tray.exe"
Type: files; Name: "{app}\net-merge.ico"
Type: files; Name: "{autoprograms}\net-merge.lnk"
Type: files; Name: "{autodesktop}\net-merge.lnk"

[Files]
Source: "dist\netfuse.exe"; DestDir: "{app}"; Flags: ignoreversion
Source: "dist\netfuse-tray.exe"; DestDir: "{app}"; Flags: ignoreversion
Source: "dist\wintun.dll"; DestDir: "{app}"; Flags: ignoreversion
Source: "dist\wintun-LICENSE.txt"; DestDir: "{app}"; Flags: ignoreversion
Source: "dist\netfuse.ico"; DestDir: "{app}"; Flags: ignoreversion
Source: "LICENSE"; DestDir: "{app}"; Flags: ignoreversion
Source: "THIRD-PARTY-NOTICES.md"; DestDir: "{app}"; Flags: ignoreversion
Source: "README.md"; DestDir: "{app}"; Flags: ignoreversion isreadme

[Icons]
Name: "{autoprograms}\NetFuse"; Filename: "{app}\netfuse-tray.exe"; IconFilename: "{app}\netfuse.ico"; Comment: "Use all your network adapters at once"
Name: "{autodesktop}\NetFuse"; Filename: "{app}\netfuse-tray.exe"; IconFilename: "{app}\netfuse.ico"; Tasks: desktopicon

[Run]
Filename: "{app}\netfuse.exe"; Parameters: "autostart on"; Flags: runhidden; Tasks: autostart; StatusMsg: "Enabling start at sign-in..."
; The installer is already elevated, so the tray starts without a second UAC prompt.
Filename: "{app}\netfuse-tray.exe"; Description: "Start NetFuse now"; Flags: nowait postinstall skipifsilent

[UninstallRun]
Filename: "{app}\netfuse.exe"; Parameters: "autostart off"; Flags: runhidden; RunOnceId: "AutostartOff"

[UninstallDelete]
Type: filesandordirs; Name: "{localappdata}\netfuse"

[Code]
// Turn netfuse off and make sure no copy is running before files are replaced or removed.
// Killing it is safe: the TUN adapter and its routes disappear with the process.
procedure StopNetMerge;
var
  rc: Integer;
begin
  if FileExists(ExpandConstant('{app}\netfuse.exe')) then
    Exec(ExpandConstant('{app}\netfuse.exe'), 'quit', '', SW_HIDE, ewWaitUntilTerminated, rc);
  Exec(ExpandConstant('{sys}\taskkill.exe'), '/F /IM netfuse-tray.exe', '', SW_HIDE, ewWaitUntilTerminated, rc);
  Exec(ExpandConstant('{sys}\taskkill.exe'), '/F /IM net-merge-tray.exe', '', SW_HIDE, ewWaitUntilTerminated, rc);
  Exec(ExpandConstant('{sys}\taskkill.exe'), '/F /IM netfuse.exe', '', SW_HIDE, ewWaitUntilTerminated, rc);
  Exec(ExpandConstant('{sys}\taskkill.exe'), '/F /IM net-merge.exe', '', SW_HIDE, ewWaitUntilTerminated, rc);
  // start at sign-in as net-merge set it up: the old scheduled task (it points at the exe removed above)
  Exec(ExpandConstant('{sys}\schtasks.exe'), '/Delete /TN net-merge /F', '', SW_HIDE, ewWaitUntilTerminated, rc);
end;

function PrepareToInstall(var NeedsRestart: Boolean): String;
begin
  StopNetMerge;
  Result := '';
end;

procedure CurUninstallStepChanged(CurUninstallStep: TUninstallStep);
begin
  if CurUninstallStep = usUninstall then
    StopNetMerge;
end;
