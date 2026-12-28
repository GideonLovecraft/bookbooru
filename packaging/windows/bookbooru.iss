#define MyAppName "Bookbooru"
#define MyAppVersion "1.9.1"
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
VersionInfoVersion={#MyAppVersion}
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
Filename: "{app}\{#MyAppExeName}"; Parameters: "install-paths -config ""{code:GetConfigPath}"" -data ""{code:GetDataDir}"" -library ""{code:GetLibraryDir}"" -plugins ""{code:GetPluginsDir}"""; Flags: runhidden waituntilterminated runasoriginaluser; Check: ShouldApplyPaths; StatusMsg: "Saving Bookbooru folder settings..."
Filename: "{app}\{#MyAppExeName}"; Parameters: "-desktop"; Description: "{cm:LaunchProgram,{#MyAppName}}"; Flags: nowait postinstall skipifsilent runasoriginaluser

[UninstallRun]
Filename: "{sys}\taskkill.exe"; Parameters: "/f /im {#MyAppExeName}"; Flags: runhidden; RunOnceId: "StopBookbooru"

[Code]
var
  PathsPage: TInputDirWizardPage;
  ConfigDir, ConfigPath: String;
  ExistingConfig, ApplyPaths, ParsedConfig: Boolean;
  DeleteAppData: Boolean;
  UninstallConfigDir, UninstallConfigPath, UninstallDataDir, UninstallLibraryDir, UninstallPluginsDir: String;
  GalleryPathList: String;

const
  InstallRegKey = 'Software\Bookbooru\Install';

function NormalizePath(const S: String): String;
var
  P: String;
begin
  P := S;
  StringChangeEx(P, '/', '\', True);
  while (Length(P) > 3) and (P[Length(P)] = '\') do
    Delete(P, Length(P), 1);
  Result := Lowercase(P);
end;

function SameOrInside(const Child, Parent: String): Boolean;
var
  C, P: String;
begin
  C := NormalizePath(Child);
  P := NormalizePath(Parent);
  Result := (C = P) or (Copy(C, 1, Length(P) + 1) = P + '\');
end;

function GalleryListOverlaps(const Dir: String): Boolean;
var
  Rest, One: String;
  P: Integer;
begin
  Result := False;
  Rest := GalleryPathList;
  while Rest <> '' do
  begin
    P := Pos(#13#10, Rest);
    if P = 0 then
    begin
      One := Rest;
      Rest := '';
    end
    else
    begin
      One := Copy(Rest, 1, P - 1);
      Rest := Copy(Rest, P + 2, Length(Rest));
    end;
    if (One <> '') and (SameOrInside(One, Dir) or SameOrInside(Dir, One)) then
    begin
      Result := True;
      Exit;
    end;
  end;
end;

function StripTomlComment(const S: String): String;
var
  I: Integer;
  Quote: Char;
begin
  Quote := #0;
  I := 1;
  while I <= Length(S) do
  begin
    if Quote <> #0 then
    begin
      if (S[I] = '\') and (Quote = '"') then
        Inc(I)
      else if S[I] = Quote then
        Quote := #0;
    end
    else if (S[I] = '"') or (S[I] = '''') then
      Quote := S[I]
    else if S[I] = '#' then
    begin
      Result := Trim(Copy(S, 1, I - 1));
      Exit;
    end;
    Inc(I);
  end;
  Result := Trim(S);
end;

function UnescapeToml(const S: String): String;
var
  I: Integer;
begin
  Result := '';
  I := 1;
  while I <= Length(S) do
  begin
    if (S[I] = '\') and (I < Length(S)) then
    begin
      Inc(I);
      case S[I] of
        'n': Result := Result + #10;
        'r': Result := Result + #13;
        't': Result := Result + #9;
        '"': Result := Result + '"';
        '\': Result := Result + '\';
      else
        Result := Result + S[I];
      end;
    end
    else
      Result := Result + S[I];
    Inc(I);
  end;
end;

function TomlString(const Raw: String): String;
var
  S: String;
begin
  S := StripTomlComment(Raw);
  if Length(S) >= 2 then
  begin
    if S[1] = '"' then
    begin
      Result := UnescapeToml(Copy(S, 2, Length(S) - 2));
      Exit;
    end;
    if S[1] = '''' then
    begin
      Result := Copy(S, 2, Length(S) - 2);
      Exit;
    end;
  end;
  Result := S;
end;

// Reads the handful of path keys this installer needs. The full TOML file is
// never rewritten here: bookbooru install-paths does that through the app's
// own config loader, preserving every other setting.
function ReadConfigPaths(const FileName, FallbackData, FallbackLibrary, FallbackPlugins: String;
  var DataDir, LibraryDir, PluginsDir: String): Boolean;
var
  Lines: TArrayOfString;
  I, P: Integer;
  Line, Key, Val, Section, DefaultGallery, FirstGallery, CurName, CurPath: String;
  HaveData, HavePlugins, FoundLibrary: Boolean;
begin
  Result := False;
  GalleryPathList := '';
  DataDir := FallbackData;
  LibraryDir := FallbackLibrary;
  PluginsDir := FallbackPlugins;
  if not LoadStringsFromFile(FileName, Lines) then
    Exit;

  DefaultGallery := '';
  Section := '';
  for I := 0 to GetArrayLength(Lines) - 1 do
  begin
    Line := Trim(Lines[I]);
    if (Line = '') or (Copy(Line, 1, 1) = '#') then
      Continue;
    if (Length(Line) >= 4) and (Copy(Line, 1, 2) = '[[') and (Copy(Line, Length(Line) - 1, 2) = ']]') then
    begin
      Section := Trim(Copy(Line, 3, Length(Line) - 4));
      Continue;
    end;
    if (Length(Line) >= 2) and (Copy(Line, 1, 1) = '[') and (Copy(Line, Length(Line), 1) = ']') then
    begin
      Section := Trim(Copy(Line, 2, Length(Line) - 2));
      Continue;
    end;
    P := Pos('=', Line);
    if P <= 1 then
      Continue;
    if Section = '' then
    begin
      Key := Trim(Copy(Line, 1, P - 1));
      if Key = 'default_gallery' then
        DefaultGallery := TomlString(Copy(Line, P + 1, Length(Line)));
    end;
  end;

  Section := '';
  FirstGallery := '';
  CurName := '';
  CurPath := '';
  HaveData := False;
  HavePlugins := False;
  FoundLibrary := False;
  for I := 0 to GetArrayLength(Lines) - 1 do
  begin
    Line := Trim(Lines[I]);
    if (Line = '') or (Copy(Line, 1, 1) = '#') then
      Continue;
    if (Length(Line) >= 4) and (Copy(Line, 1, 2) = '[[') and (Copy(Line, Length(Line) - 1, 2) = ']]') then
    begin
      Section := Trim(Copy(Line, 3, Length(Line) - 4));
      CurName := '';
      CurPath := '';
      Continue;
    end;
    if (Length(Line) >= 2) and (Copy(Line, 1, 1) = '[') and (Copy(Line, Length(Line), 1) = ']') then
    begin
      Section := Trim(Copy(Line, 2, Length(Line) - 2));
      Continue;
    end;
    P := Pos('=', Line);
    if P <= 1 then
      Continue;
    Key := Trim(Copy(Line, 1, P - 1));
    Val := TomlString(Copy(Line, P + 1, Length(Line)));
    if Section = 'paths' then
    begin
      if Key = 'data_path' then
      begin
        DataDir := Val;
        HaveData := True;
      end
      else if Key = 'plugins_path' then
      begin
        PluginsDir := Val;
        HavePlugins := True;
      end;
    end
    else if Section = 'galleries' then
    begin
      if Key = 'name' then
        CurName := Val
      else if Key = 'gallery_path' then
      begin
        CurPath := Val;
        GalleryPathList := GalleryPathList + CurPath + #13#10;
      end;
      if CurPath <> '' then
      begin
        if FirstGallery = '' then
          FirstGallery := CurPath;
        if (DefaultGallery <> '') and (CurName = DefaultGallery) then
        begin
          LibraryDir := CurPath;
          FoundLibrary := True;
        end;
      end;
    end;
  end;
  if not FoundLibrary and (FirstGallery <> '') then
    LibraryDir := FirstGallery;
  if not HaveData then
    DataDir := FallbackData;
  if not HavePlugins then
    PluginsDir := FallbackPlugins;
  Result := True;
end;

function ValidateFolders(const DataDir, LibraryDir, PluginsDir: String): Boolean;
begin
  Result := False;
  if (Trim(DataDir) = '') or (Trim(LibraryDir) = '') or (Trim(PluginsDir) = '') then
  begin
    MsgBox('Choose a data folder, a library folder and a plugins folder.', mbError, MB_OK);
    Exit;
  end;
  if SameOrInside(LibraryDir, DataDir) or SameOrInside(DataDir, LibraryDir) or
     SameOrInside(LibraryDir, PluginsDir) or SameOrInside(PluginsDir, LibraryDir) or
     SameOrInside(LibraryDir, ConfigDir) or SameOrInside(ConfigDir, LibraryDir) then
  begin
    MsgBox('The library folder must be separate from the data, plugins and configuration folders.' + #13#10 +
      'The uninstaller cleans the application folders and can only keep a library that is not inside them.',
      mbError, MB_OK);
    Exit;
  end;
  if GalleryListOverlaps(DataDir) or GalleryListOverlaps(PluginsDir) or GalleryListOverlaps(ConfigDir) then
  begin
    MsgBox('One of the configured gallery folders overlaps the data, plugins or configuration folder.' + #13#10 +
      'Choose folders outside the galleries so the uninstaller can clean application data without touching books.',
      mbError, MB_OK);
    Exit;
  end;
  Result := True;
end;

function FindDBInDir(const Dir: String; Depth: Integer): String;
var
  FindRec: TFindRec;
  Path: String;
begin
  Result := '';
  if Depth < 0 then
    Exit;
  if not FindFirst(AddBackslash(Dir) + '*', FindRec) then
    Exit;
  try
    repeat
      if (FindRec.Name <> '.') and (FindRec.Name <> '..') then
      begin
        Path := AddBackslash(Dir) + FindRec.Name;
        if (FindRec.Attributes and $10) <> 0 then
        begin
          Result := FindDBInDir(Path, Depth - 1);
          if Result <> '' then
            Exit;
        end
        else if Lowercase(FindRec.Name) = 'bookbooru.db' then
        begin
          Result := Path;
          Exit;
        end;
      end;
    until not FindNext(FindRec);
  finally
    FindClose(FindRec);
  end;
end;

function GetConfigPath(Param: String): String;
begin
  Result := ConfigPath;
end;

function GetDataDir(Param: String): String;
begin
  Result := PathsPage.Values[0];
end;

function GetLibraryDir(Param: String): String;
begin
  Result := PathsPage.Values[1];
end;

function GetPluginsDir(Param: String): String;
begin
  Result := PathsPage.Values[2];
end;

function ShouldApplyPaths: Boolean;
begin
  Result := ApplyPaths;
end;

procedure InitializeWizard;
var
  DataDir, LibraryDir, PluginsDir, DefaultData, DefaultLibrary, DefaultPlugins: String;
  Previous: String;
begin
  ConfigDir := ExpandConstant('{userappdata}\bookbooru');
  ConfigPath := AddBackslash(ConfigDir) + 'bookbooru.toml';
  DefaultData := ExpandConstant('{localappdata}\bookbooru');
  DefaultLibrary := ExpandConstant('{userdocs}\bookbooru');
  DefaultPlugins := AddBackslash(ConfigDir) + 'plugins';
  ExistingConfig := FileExists(ConfigPath);
  ApplyPaths := True;
  ParsedConfig := True;
  DataDir := DefaultData;
  LibraryDir := DefaultLibrary;
  PluginsDir := DefaultPlugins;
  if ExistingConfig then
  begin
    ParsedConfig := ReadConfigPaths(ConfigPath, DefaultData, DefaultLibrary, DefaultPlugins,
      DataDir, LibraryDir, PluginsDir);
    if not ParsedConfig then
    begin
      ApplyPaths := False;
      MsgBox('An existing Bookbooru configuration was found but could not be read.' + #13#10 +
        'Setup will leave the configured data, library and plugin folders unchanged.' + #13#10 +
        'You can edit bookbooru.toml later to change them.', mbInformation, MB_OK);
    end;
  end
  else
  begin
    Previous := GetPreviousData('DataDir', '');
    if Previous <> '' then DataDir := Previous;
    Previous := GetPreviousData('LibraryDir', '');
    if Previous <> '' then LibraryDir := Previous;
    Previous := GetPreviousData('PluginsDir', '');
    if Previous <> '' then PluginsDir := Previous;
  end;

  PathsPage := CreateInputDirPage(wpSelectDir,
    'Bookbooru Folders',
    'Where should Bookbooru keep its files?',
    'Data holds the database, covers, caches and download history. The library is your books folder; ' +
    'the uninstaller never removes it. Plugins holds installed plugins.',
    False, 'New Folder');
  PathsPage.Add('Data folder (database, covers, caches):');
  PathsPage.Add('Library folder (your books):');
  PathsPage.Add('Plugins folder:');
  PathsPage.Values[0] := DataDir;
  PathsPage.Values[1] := LibraryDir;
  PathsPage.Values[2] := PluginsDir;
end;

procedure RegisterPreviousData(PreviousDataKey: Integer);
begin
  SetPreviousData(PreviousDataKey, 'DataDir', PathsPage.Values[0]);
  SetPreviousData(PreviousDataKey, 'LibraryDir', PathsPage.Values[1]);
  SetPreviousData(PreviousDataKey, 'PluginsDir', PathsPage.Values[2]);
end;

function ShouldSkipPage(PageID: Integer): Boolean;
begin
  Result := (not ApplyPaths) and (PageID = PathsPage.ID);
end;

function NextButtonClick(CurPageID: Integer): Boolean;
var
  DB: String;
begin
  Result := True;
  if CurPageID <> PathsPage.ID then
    Exit;
  if not ValidateFolders(PathsPage.Values[0], PathsPage.Values[1], PathsPage.Values[2]) then
  begin
    Result := False;
    Exit;
  end;
  if WizardSilent then
    Exit;
  DB := FindDBInDir(PathsPage.Values[0], 4);
  if DB <> '' then
    MsgBox('Existing Bookbooru database found:' + #13#10 + DB + #13#10#13#10 +
      'It will be kept and used, including its download and tag history.', mbInformation, MB_OK)
  else
    MsgBox('No existing Bookbooru database was found in the selected data folder.' + #13#10 +
      'A new database will be created there.', mbInformation, MB_OK);
end;

procedure CurStepChanged(CurStep: TSetupStep);
begin
  if CurStep = ssPostInstall then
  begin
    RegWriteStringValue(HKLM, InstallRegKey, 'DataDir', PathsPage.Values[0]);
    RegWriteStringValue(HKLM, InstallRegKey, 'LibraryDir', PathsPage.Values[1]);
    RegWriteStringValue(HKLM, InstallRegKey, 'PluginsDir', PathsPage.Values[2]);
    RegWriteStringValue(HKLM, InstallRegKey, 'ConfigPath', ConfigPath);
  end;
end;

procedure LoadUninstallPaths;
var
  DefaultData, DefaultLibrary, DefaultPlugins, Value: String;
begin
  UninstallConfigDir := ExpandConstant('{userappdata}\bookbooru');
  UninstallConfigPath := AddBackslash(UninstallConfigDir) + 'bookbooru.toml';
  DefaultData := ExpandConstant('{localappdata}\bookbooru');
  DefaultLibrary := ExpandConstant('{userdocs}\bookbooru');
  DefaultPlugins := AddBackslash(UninstallConfigDir) + 'plugins';
  UninstallDataDir := DefaultData;
  UninstallLibraryDir := DefaultLibrary;
  UninstallPluginsDir := DefaultPlugins;
  if FileExists(UninstallConfigPath) and
     ReadConfigPaths(UninstallConfigPath, DefaultData, DefaultLibrary, DefaultPlugins,
       UninstallDataDir, UninstallLibraryDir, UninstallPluginsDir) then
  begin
    // The current configuration is authoritative, including a library moved
    // after installation.
  end
  else
  begin
    if RegQueryStringValue(HKLM, InstallRegKey, 'ConfigPath', Value) and (Value <> '') then
      UninstallConfigPath := Value;
    if RegQueryStringValue(HKLM, InstallRegKey, 'DataDir', Value) and (Value <> '') then
      UninstallDataDir := Value;
    if RegQueryStringValue(HKLM, InstallRegKey, 'LibraryDir', Value) and (Value <> '') then
      UninstallLibraryDir := Value;
    if RegQueryStringValue(HKLM, InstallRegKey, 'PluginsDir', Value) and (Value <> '') then
      UninstallPluginsDir := Value;
  end;
  UninstallConfigDir := ExtractFileDir(UninstallConfigPath);
end;

function CanRemoveFolder(const Dir, Library: String): Boolean;
begin
  Result := (Trim(Dir) <> '') and not SameOrInside(Library, Dir) and not SameOrInside(Dir, Library) and
    not GalleryListOverlaps(Dir);
end;

procedure CurUninstallStepChanged(CurUninstallStep: TUninstallStep);
var
  Removed: Boolean;
begin
  if CurUninstallStep = usUninstall then
  begin
    DeleteAppData := False;
    LoadUninstallPaths;
    if UninstallSilent then
      Exit;
    DeleteAppData := MsgBox('Delete Bookbooru application data and plugins?' + #13#10#13#10 +
      'This removes the database (including download and tag history), caches, settings, themes and plugins.' + #13#10 +
      'Your books library is kept:' + #13#10 + UninstallLibraryDir + #13#10#13#10 +
      'Choose No to keep the application data.', mbConfirmation, MB_YESNO or MB_DEFBUTTON2) = IDYES;
  end
  else if CurUninstallStep = usPostUninstall then
  begin
    if DeleteAppData and (not UninstallSilent) then
    begin
      Removed := True;
      if CanRemoveFolder(UninstallDataDir, UninstallLibraryDir) then
      begin
        if DirExists(UninstallDataDir) and not DelTree(UninstallDataDir, True, True, True) then
          Removed := False;
      end
      else
      begin
        Removed := False;
        MsgBox('The data folder overlaps the library folder, so it was not deleted:' + #13#10 +
          UninstallDataDir, mbError, MB_OK);
      end;
      if CanRemoveFolder(UninstallPluginsDir, UninstallLibraryDir) then
      begin
        if DirExists(UninstallPluginsDir) and not DelTree(UninstallPluginsDir, True, True, True) then
          Removed := False;
      end
      else
      begin
        Removed := False;
        MsgBox('The plugins folder overlaps the library folder, so it was not deleted:' + #13#10 +
          UninstallPluginsDir, mbError, MB_OK);
      end;
      if CanRemoveFolder(UninstallConfigDir, UninstallLibraryDir) then
      begin
        if DirExists(UninstallConfigDir) and not DelTree(UninstallConfigDir, True, True, True) then
          Removed := False;
      end
      else
      begin
        Removed := False;
        MsgBox('The configuration folder overlaps the library folder, so it was not deleted:' + #13#10 +
          UninstallConfigDir, mbError, MB_OK);
      end;
      if not Removed then
        MsgBox('Some Bookbooru application data could not be removed. Close Bookbooru and delete the folders manually.',
          mbError, MB_OK);
    end;
    RegDeleteKeyIncludingSubkeys(HKLM, InstallRegKey);
  end;
end;
