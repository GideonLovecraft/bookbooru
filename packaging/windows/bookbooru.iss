#define MyAppName "Bookbooru"
#define MyAppVersion "1.5.5"
#define MyAppPublisher "GideonLovecraft"
#define MyAppURL "https://github.com/GideonLovecraft/bookbooru"
#define MyAppExeName "bookbooru.exe"

[Setup]
AppId={{B7D8E7D4-4A8B-4E03-9F26-3A2F6C6E9B1D}
AppName={#MyAppName}
AppVersion={#MyAppVersion}
AppVerName={#MyAppName} {#MyAppVersion}
AppPublisher={#MyAppPublisher}
AppPublisherURL={#MyAppURL}
AppSupportURL={#MyAppURL}/issues
AppUpdatesURL={#MyAppURL}/releases
AppComments=Local tag-first booru for books
DefaultDirName={autopf}\{#MyAppName}
DefaultGroupName={#MyAppName}
DisableProgramGroupPage=yes
ArchitecturesAllowed=x64compatible
ArchitecturesInstallIn64BitMode=x64compatible
PrivilegesRequired=admin
Uninstallable=yes
UninstallDisplayName={#MyAppName}
OutputDir=..\..\dist\v{#MyAppVersion}
OutputBaseFilename=bookbooru-v{#MyAppVersion}-windows-installer
Compression=lzma2
SolidCompression=yes
WizardStyle=modern
SetupIconFile=bookbooru.ico
WizardImageFile=bookbooru-wizard.bmp
WizardSmallImageFile=bookbooru-small.bmp
UninstallDisplayIcon={app}\bookbooru.ico
LicenseFile=..\..\LICENSE
VersionInfoVersion={#MyAppVersion}.0
VersionInfoCompany={#MyAppPublisher}
VersionInfoDescription={#MyAppName} installer
VersionInfoProductName={#MyAppName}
VersionInfoProductVersion={#MyAppVersion}

[Languages]
Name: "english"; MessagesFile: "compiler:Default.isl"

[Tasks]
Name: "desktopicon"; Description: "{cm:CreateDesktopIcon}"; GroupDescription: "{cm:AdditionalIcons}"

[Files]
Source: "..\..\dist\v{#MyAppVersion}\bookbooru-windows.exe"; DestDir: "{app}"; DestName: "{#MyAppExeName}"; Flags: ignoreversion
Source: "..\..\README.md"; DestDir: "{app}"; Flags: ignoreversion
Source: "..\..\LICENSE"; DestDir: "{app}"; Flags: ignoreversion
Source: "..\..\CHANGELOG.md"; DestDir: "{app}"; Flags: ignoreversion
Source: "..\..\docs\project-brief.md"; DestDir: "{app}\docs"; Flags: ignoreversion
Source: "..\..\docs\ports.md"; DestDir: "{app}\docs"; Flags: ignoreversion
Source: "..\..\docs\model-lifecycle.md"; DestDir: "{app}\docs"; Flags: ignoreversion
Source: "bookbooru.ico"; DestDir: "{app}"; Flags: ignoreversion

[Icons]
Name: "{group}\{#MyAppName}"; Filename: "{app}\{#MyAppExeName}"; Parameters: "-desktop"; WorkingDir: "{app}"; IconFilename: "{app}\bookbooru.ico"; Comment: "Open {#MyAppName}"
Name: "{autodesktop}\{#MyAppName}"; Filename: "{app}\{#MyAppExeName}"; Parameters: "-desktop"; WorkingDir: "{app}"; IconFilename: "{app}\bookbooru.ico"; Comment: "Open {#MyAppName}"; Tasks: desktopicon

[Run]
Filename: "{app}\{#MyAppExeName}"; Parameters: "-desktop"; Description: "{cm:LaunchProgram,{#MyAppName}}"; Flags: nowait postinstall skipifsilent runasoriginaluser

[UninstallRun]
Filename: "{sys}\taskkill.exe"; Parameters: "/f /im {#MyAppExeName}"; Flags: runhidden; RunOnceId: "StopBookbooru"
