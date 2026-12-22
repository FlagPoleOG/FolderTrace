package main

import "testing"

// The first set is what the rules were worked out on.
const knownShapes = `
# Python
Local\uv | uv ; Astral ; path | Tools (Python) | cache\CACHEDIR.TAG cache\archive-v0\a1\{scipy,torch,numpy}\lib.pyd*900M cache\archive-v0\a1\scipy\io\tests\data\{a,b}.sav*20K cache\wheels-v5\pypi\x.msgpack cache\simple-v16\pypi\numpy.rkyv
Roaming\uv | uv ; Astral ; path | Tools (Python) | python\cpython-3.12.7-windows-x86_64-none\python.exe python\cpython-3.12.7-windows-x86_64-none\Lib\site-packages\pip\x.py*9M python\cpython-3.12.7-windows-x86_64-none\python312.dll*6M tools\ruff\Scripts\ruff.exe
Local\pip | Python 3.12.4 (64-bit) ; Python Software Foundation ; pc | Tools (Python) | cache\http-v2\a\b\c\d\e\abc*40M cache\selfcheck\x cache\wheels\aa\x.whl*2M
Local\Programs\Python | Python 3.12.4 (64-bit) ; Python Software Foundation ; pc | Tools (Python) | Python312\python.exe Python312\python312.dll*6M Python312\Lib\site-packages\pip\x.py*9M Python312\Lib\os.py*5M Launcher\py.exe
Roaming\Python | | Tools (Python) | Python312\site-packages\requests\{a,b}.py*3M Python312\Scripts\x.exe
Local\pypoetry | | Tools (Python) | Cache\artifacts\aa\bb\{x,y}.whl*20M Cache\virtualenvs\p\Lib\site-packages\a.py*2M
Roaming\jupyter | | - | runtime\{a,b}.json kernels\python3\kernel.json
# Node.js
Local\npm-cache | | Tools (Node.js) | _cacache\content-v2\sha512\{a,b}\x*30M _logs\x.log
Roaming\npm | | Tools (Node.js) | {npm,tsc}.cmd node_modules\typescript\lib\tsc.js*9M node_modules\npm\x.js*3M
Local\Yarn | | Tools (Node.js) | Cache\v6\npm-react-1-abc\node_modules\react\{index,a}.js*3M Cache\v6\npm-react-1-abc\node_modules\react\.yarn-metadata.json
Local\pnpm | | Tools (Node.js) | store\v10\files\{a1,b2}\abc*30M nodejs\22.1.0\node.exe*80M
Local\pnpm-cache | | Tools (Node.js) | metadata-v1.3\registry.npmjs.org\{a,b}.json*2M
Local\node-gyp | | Tools (Node.js) | Cache\20.11.0\include\node\{node,v8}.h*200K Cache\20.11.0\include\node\common.gypi
Roaming\nvm | NVM for Windows 1.1.12 ; Ecor Ventures LLC ; pc | Tools (Node.js) | v20.11.0\node.exe*70M v20.11.0\node_modules\npm\x.js*9M nvm.exe*5M settings.txt
Roaming\fnm_multishells | | - | {1,2}\x
# Other languages and tools
Local\NuGet | | Tools (.NET) | v3-cache\670c1461c29885f9aa22c281d8b7da90845b38e4$ps_\{a,b}.dat*9M plugins-cache\x.dat
Local\go-build | | Tools (Go) | README trim.txt
Local\Coursier | | Tools (Java) | cache\v1\https\repo1.maven.org\maven2\a\1\{a,b}.jar*2M cache\v1\https\repo1.maven.org\maven2\a\1\{a,b}.pom*900K
Local\ms-playwright | | - | chromium-1148\chrome-win\chrome.exe*170M chromium-1148\chrome-win\chrome.dll*200M firefox-1466\firefox\firefox.exe
Local\Cypress | | - | Cache\13.6.0\Cypress\Cypress.exe*170M
Local\electron-builder | | - | Cache\nsis\nsis-3.0.4.1\makensis.exe*3M
Local\Docker | Docker Desktop ; Docker Inc. ; pc | Tools (Docker) | wsl\disk\docker_data.vhdx*12G log\host\x.log
Local\Packages\CanonicalGroupLimited.Ubuntu22.04LTS_79rhkp1fndgsc | Ubuntu ; Canonical Group Limited ; store | Linux (WSL) | LocalState\ext4.vhdx*8G
Roaming\Code | Microsoft Visual Studio Code (User) ; Microsoft Corporation ; pc | Code editor | User\workspaceStorage\a\state.vscdb*3M User\globalStorage\state.vscdb GPUCache\data_0 Local\ State Cache\Cache_Data\f_1*90M
Local\Programs\Microsoft\ VS\ Code | Microsoft Visual Studio Code (User) ; Microsoft Corporation ; pc* | Developer tools | Code.exe*170M resources\app\node_modules\x\a.js*30M resources\app\extensions\python\x.py
Roaming\Cursor | Cursor (User) ; Anysphere ; pc | Code editor | User\workspaceStorage\a\state.vscdb*3M User\globalStorage\state.vscdb*900M CachedData\x\a*90M Local\ State GPUCache\data_0
Roaming\JetBrains\IntelliJIdea2024.3 | IntelliJ IDEA 2024.3 ; JetBrains s.r.o. ; pc | Code editor | options\editor.xml codestyles\Default.xml keymaps\x.xml idea64.exe.vmoptions plugins\x\lib\x.jar*30M
Local\JetBrains\PyCharmCE2024.3 | PyCharm Community Edition 2024.3 ; JetBrains s.r.o. ; pc | Developer tools | index\stubs\x*90M vcs-log\a\b*3M caches\content.dat*40M log\idea.log
Local\GitHubDesktop | GitHub Desktop ; GitHub, Inc. ; pc | Developer tools | app-3.4.9\GitHubDesktop.exe*170M packages\GitHubDesktop-3.4.9-full.nupkg*140M Update.exe
Roaming\Postman | Postman x86_64 11.20.0 ; Postman ; pc | Developer tools | Partitions\x\IndexedDB\a*4M GPUCache\data_0 Local\ State logs\x.log
Roaming\Insomnia | Insomnia ; Kong ; pc | - | insomnia.Request.db GPUCache\data_0 Local\ State
# AI
Local\Ollama | Ollama version 0.40.25 ; Ollama ; pc | AI tools | app.log server.log db.sqlite updates\x*2M
Roaming\LM\ Studio | LM Studio 0.3.5 ; LM Studio ; pc | AI tools | GPUCache\data_0 Local\ State logs\main.log Code\ Cache\js\a*3M
Local\nomic.ai | | AI models | GPT4All\{a,b}.gguf*4G GPT4All\localdocs_v3.db
Roaming\Jan | Jan 0.5.13 ; Homebrew Computer Pte. Ltd. ; pc | AI models | data\llamacpp\models\qwen\model.gguf*5G GPUCache\data_0
Local\Programs\@comfyorgcomfyui-electron | ComfyUI 0.4.9 ; Comfy Org ; pc | - | ComfyUI.exe*180M resources\ComfyUI\{a,b}.py*3M resources\app.asar*30M
# Browsers and things that look like them
Local\Google\Chrome | Google Chrome ; Google LLC ; pc | Web browser | User\ Data\Default\{Bookmarks,History,Cookies} User\ Data\Default\Cache\f_1*400M User\ Data\Local\ State User\ Data\Default\GPUCache\data_0
Local\BraveSoftware | Brave ; Brave Software Inc ; pc | Web browser | Brave-Browser\User\ Data\Default\{Bookmarks,History} Brave-Browser\User\ Data\Default\Cache\f_1*400M Brave-Browser\Application\brave.exe
Roaming\Opera\ Software | Opera Stable 115 ; Opera Software ; pc | Web browser | Opera\ Stable\Default\{Bookmarks,History} Opera\ Stable\Local\ State
Local\Mozilla\Firefox | Mozilla Firefox (x64 en-US) ; Mozilla ; pc | Web browser | Profiles\x.default-release\cache2\entries\A*300M Profiles\x.default-release\startupCache\a.bin*3M
Roaming\Mozilla\Firefox | Mozilla Firefox (x64 en-US) ; Mozilla ; pc | Web browser | Profiles\x.default-release\{places.sqlite,key4.db}*5M Profiles\x.default-release\sessionstore-backups\recovery.jsonlz4
Roaming\Thunderbird | Mozilla Thunderbird (x64 en-US) ; Mozilla ; pc | Email | Profiles\x.default\{places.sqlite,global-messages-db.sqlite}*5M Profiles\x.default\ImapMail\imap.x.com\INBOX*300M Profiles\x.default\sessionstore-backups\a
Roaming\Zotero | Zotero ; Corporation for Digital Scholarship ; pc | - | Zotero\Profiles\x.default\{places.sqlite,prefs.js}
Roaming\discord | Discord ; Discord Inc. ; pc | Chat and calls | Cache\Cache_Data\f_1*300M GPUCache\data_0 Local\ State Local\ Storage\leveldb\a.ldb Code\ Cache\js\a*30M 1.0.9168\modules\x.js
Local\Discord | Discord ; Discord Inc. ; pc | Chat and calls | app-1.0.9168\Discord.exe*170M app-1.0.9168\resources\app.asar*9M packages\Discord-1.0.9168-full.nupkg*90M Update.exe
Roaming\Slack | Slack ; Slack Technologies Inc. ; pc | Chat and calls | Cache\Cache_Data\f_1*300M GPUCache\data_0 Local\ State IndexedDB\x\a.ldb*30M
Roaming\Notion | Notion 4.2.0 ; Notion Labs, Inc ; pc | Notes and documents | Partitions\notion\Cache\Cache_Data\f_1*300M GPUCache\data_0 notion.db*90M Local\ State
Roaming\obsidian | Obsidian ; Obsidian ; pc | Notes and documents | Cache\Cache_Data\f_1*30M GPUCache\data_0 obsidian.json obsidian-1.8.7.asar*20M
Roaming\Signal | Signal 7.40.0 ; Signal Messenger, LLC ; pc | Chat and calls | attachments.noindex\aa\{a,b}*30M GPUCache\data_0 sql\db.sqlite*90M
Roaming\Bitwarden | Bitwarden ; Bitwarden Inc. ; pc | Password manager | data.json GPUCache\data_0 Local\ State
Local\Packages\5319275A.WhatsAppDesktop_cv1g1gvanyjgm | WhatsApp Desktop ; WhatsApp Inc. ; store | - | LocalState\EBWebView\Default\{History,Favicons} LocalState\EBWebView\Default\Cache\f_1*200M LocalCache\x
Local\SomeWebViewApp | | - | EBWebView\Default\{History,Bookmarks} EBWebView\Default\Cache\f_1*90M EBWebView\Local\ State
Local\Steam | Steam ; Valve Corporation ; pc | Game launcher | htmlcache\Default\{History,Cookies} htmlcache\Default\Cache\f_1*200M htmlcache\Local\ State widevine\x.dll
Local\EpicGamesLauncher | Epic Games Launcher ; Epic Games, Inc. ; pc | Game launcher | Saved\Config\WindowsEditor\Engine.ini Saved\webcache_4430\Cache\f_1*200M Saved\Logs\EpicGamesLauncher.log Saved\Data\x.dat
Local\EpicGamesLauncher2 | | - | Saved\Config\Windows\Engine.ini Saved\webcache_4430\Cache\f_1*200M
Local\Battle.net | Battle.net ; Blizzard Entertainment ; pc | Game launcher | BrowserCaches\common\Cache\f_1*40M CachedData.db Account\x\account.db
Local\EADesktop | EA app ; Electronic Arts ; pc | Game launcher | Logs\x.log cache\a*3M user_1.ini
# Games
Local\Pal | Palworld ; ; steam | Game (Unreal) | Saved\SaveGames\7656\A1\Level.sav*9M Saved\Config\Windows\Engine.ini Saved\Crashes\a\x.dmp
Local\PioneerGame | ARC Raiders ; ; steam | Game (Unreal) | Saved\SaveGames\x.sav Saved\Config\WindowsClient\GameUserSettings.ini Saved\Logs\PioneerGame.log
Local\Discovery@400 | | Game (Unreal) | Saved\SaveGames\slot.sav Saved\Config\WindowsClient\GameUserSettings.ini
Local\UnrealEngine | | - | 5.4\Saved\Config\WindowsEditor\EditorPerProjectUserSettings.ini Common\DerivedDataCache\a*300M
LocalLow\IronGate\Valheim | Valheim ; ; steam | Game (Unity) | Player.log Player-prev.log worlds_local\w.db*9M worlds_local\w.fwl characters\a.fch
LocalLow\Team\ Cherry\Hollow\ Knight | | Game (Unity) | Player.log user1.dat saves\user1.dat*90K output_log.txt
LocalLow\DenchiSoft\VTube\ Studio | VTube Studio ; ; steam | - | Player.log Unity\x\Analytics\values
LocalLow\Acme\Kitchen\ Planner | | - | Player.log settings.json
Roaming\Godot\app_userdata\Cave\ Game | | - | logs\godot.log shader_cache\a*3M settings.cfg
Roaming\Godot\app_userdata\Brotato | Brotato ; ; steam | Game | logs\godot.log user\save_v2.sav
Roaming\.minecraft | Minecraft Launcher ; Mojang ; pc | Game | versions\1.21\1.21.jar*25M libraries\org\lwjgl\lwjgl\3.3.3\{a,b}.jar*3M saves\World\region\r.0.0.mca*8M runtime\java-runtime-delta\windows-x64\java-runtime-delta\bin\javaw.exe assets\objects\aa\x*90M
Roaming\PrismLauncher | Prism Launcher ; Prism Launcher Contributors ; pc | Game launcher | instances\A\.minecraft\saves\World\region\r.0.0.mca*8M libraries\a\{a,b}.jar*30M prismlauncher.cfg
Local\VALORANT | VALORANT ; Riot Games, Inc ; riot | Game (Unreal) | Saved\Config\Windows\RiotUserSettings.ini Saved\Logs\ShooterGame.log Saved\webcache\a
Local\osulazer | osu! ; ppy Pty Ltd ; pc | - | current\osu!.exe*9M packages\osulazer-2024.1-full.nupkg*100M
Roaming\CurseForge | CurseForge ; Overwolf Ltd. ; pc | - | GPUCache\data_0 Local\ State agent\x.json
Local\SaveNotGame | Ledger Tool ; Ledger Co ; pc | - | save\a.json reports\x.pdf*2M
# Discs, video, photos
Roaming\vlc | VLC media player ; VideoLAN ; pc | Music and video | vlcrc vlc-qt-interface.ini art\artistalbum\a\b\art.jpg*90K
Roaming\obs-studio | OBS Studio ; OBS Project ; pc | Recording and streaming | basic\scenes\Untitled.json global.ini logs\x.txt*900K plugin_config\obs-browser\Cache\f_1*30M plugin_config\obs-browser\GPUCache\data_0
Local\Plex\ Media\ Server | Plex Media Server ; Plex, Inc. ; pc | Music and video | Metadata\Movies\a\x*900M Plug-in\ Support\Databases\com.plexapp.plugins.library.db*90M Cache\PhotoTranscoder\a*300M Codecs\x\a.dll
Local\Spotify | Spotify ; Spotify AB ; pc | Music and video | Storage\aa\x.file*3G Browser\Cache\f_1*30M Data\a*2M Users\x\local-files.bnk
Roaming\Spotify | Spotify ; Spotify AB ; pc | Music and video | Spotify.exe*30M libcef.dll*200M Apps\xpui.spa*9M prefs
Roaming\audacity | Audacity 3.7.1 ; Audacity Team ; pc | - | audacity.cfg pluginregistry.cfg
Roaming\GIMP | GIMP 2.10.38 ; The GIMP Team ; pc | Photo and design | 2.10\gimprc 2.10\brushes\a.gbr*2M 2.10\plug-ins\x\a.py
Roaming\Blender\ Foundation | Blender ; Blender Foundation ; pc | 3D and CAD | Blender\4.4\config\userpref.blend*90K Blender\4.4\scripts\addons\x\a.py*3M Blender\4.4\extensions\.local\lib\python3.11\site-packages\b.py*9M
Local\krita | Krita (x64) 5.2.6 ; Krita Foundation ; pc | Photo and design | cache\a*3M kritadisplayrc
Roaming\HandBrake | HandBrake 1.9.0 ; ; pc | - | settings.json presets.json logs\x.txt
# Everyday tools
Local\qBittorrent | qBittorrent ; The qBittorrent project ; pc | Downloads | BT_backup\{a,b,c,d}.torrent*90K BT_backup\{a,b,c,d}.fastresume GeoDB\x.mmdb*6M logs\qbittorrent.log
Roaming\FileZilla | FileZilla 3.68.1 ; Tim Kosse ; pc | - | filezilla.xml sitemanager.xml
Roaming\TeamViewer | TeamViewer ; TeamViewer ; pc | Remote access | TeamViewer15_Logfile.log*3M MRU\RemoteSupport\a.tvc
Roaming\AnyDesk | AnyDesk ; AnyDesk Software GmbH ; pc | Remote access | user.conf ad.trace*2M thumbnails\a.png
Local\Google\DriveFS | Google Drive ; Google LLC ; pc | Cloud storage and sync | 1234\content_cache\d0\a*3G 1234\metadata_sqlite_db*90M Logs\drive_fs.txt
Local\Dropbox | Dropbox ; Dropbox, Inc. ; pc | Cloud storage and sync | instance1\x.dbx*30M logs\1\a
Local\NordVPN | NordVPN ; Nord Security ; pc | VPN | NordVPN.exe_Url_x\6.0.0.0\user.config logs\app.nwl*2M
Local\Tailscale | Tailscale ; Tailscale Inc. ; pc | VPN | tailscale-ipn.log.conf logs\a.txt
Roaming\Malwarebytes | Malwarebytes version 5.2.4 ; Malwarebytes ; pc | Security | x.json
Local\LGHUB | Logitech G HUB ; Logitech ; pc | Hardware and devices | settings.db*3M depots\1\x*30M GPUCache\data_0
Local\Corsair | Corsair iCUE5 Software ; Corsair ; pc | - | CUE5\logs\a.log*3M Profiles\x.cueprofiledata
Roaming\Everything | Everything 1.4.1.1026 (x64) ; voidtools ; pc | - | Everything.ini Everything.db*30M
Local\BlueStacks | BlueStacks App Player ; now.gg, Inc. ; pc | Emulator | Engine\Nougat64\Data.vhdx*9G Logs\x.log
# Graphics caches
Local\NVIDIA\DXCache | | Graphics cache | {a,b}.nvph*90M
Local\D3DSCache | | Graphics cache | aa\{x,y}.idx*3M
Local\AMD\DxCache | | Graphics cache | {a,b}.parc*9M
# Awkward ones
Local\AnkiProgramFiles | Anki ; ; programs | - | .venv\Lib\site-packages\aqt\{a,b}.py*30M .venv\Scripts\python.exe pyproject.toml
Local\velopack | | - | velopack.log packages\App-1.0-full.nupkg*30M
Local\Temp | | - | pip-build\site-packages\{a,b}.py*9M
Local\CrashDumps | | - | {a,b}.dmp*90M
Roaming\MysteryThing | | - | data.bin*3M
Local\Codex | Codex ; OpenAI ; store | AI tools | config.toml sessions\{a,b}.jsonl*2M
Roaming\Dolphin\ Emulator | Dolphin ; Dolphin Team ; pc | Emulator | Config\Dolphin.ini GC\MemoryCardA.USA.raw*2M StateSaves\a.s01*30M
Roaming\REAPER | REAPER (x64) ; Cockos Incorporated ; pc | - | reaper.ini Effects\{a,b}.jsfx ProjectTemplates\x.rpp
Roaming\Wallpaper\ Engine | Wallpaper Engine ; ; steam | - | config.json
Local\Yandex | | Web browser | YandexBrowser\User\ Data\Default\{Bookmarks,History} YandexBrowser\User\ Data\Local\ State YandexBrowser\Application\browser.exe
Local\Outlook\ Files | | Email | {a,b}.ost*900M
Roaming\MyElectronTool | | - | GPUCache\data_0 Local\ State Preferences Cache\Cache_Data\f_1*300M IndexedDB\x\a.ldb
`

// These two were written after the rules, to see how they do on apps they weren't made
// for. The first time through, 58 and 39 came out right, 2 and 2 wrong, and 53 and 40 had
// no tag. A few rules were widened after that.
const freshShapes = `
Roaming\Telegram\ Desktop | Telegram Desktop ; Telegram FZ-LLC ; pc | Chat and calls | tdata\user_data\cache\0\a*300M tdata\key_datas Telegram.exe*150M
Roaming\Element | Element ; Element ; pc | Chat and calls | GPUCache\data_0 IndexedDB\x\a.ldb*30M Local\ State
Roaming\Zoom | Zoom Workplace (64-bit) ; Zoom Communications, Inc. ; pc | Chat and calls | bin\Zoom.exe*3M data\zoomus.db logs\a.log
Local\TeamSpeak | TeamSpeak ; TeamSpeak Systems GmbH ; pc | Chat and calls | Default\settings.db cache\a*3M
Roaming\Mumble | Mumble (client) ; The Mumble VoIP Team ; pc | Chat and calls | mumble_settings.json Overlay\a
Roaming\Microsoft\Teams | Teams Machine-Wide Installer ; Microsoft Corporation ; pc | Chat and calls | Cache\Cache_Data\f_1*300M GPUCache\data_0 Local\ State
Local\Vivaldi | Vivaldi ; Vivaldi Technologies AS. ; pc | Web browser | User\ Data\Default\{Bookmarks,History} User\ Data\Local\ State Application\vivaldi.exe
Roaming\librewolf | LibreWolf ; LibreWolf ; pc | Web browser | Profiles\a.default\places.sqlite*5M Profiles\a.default\sessionstore-backups\a.jsonlz4
Local\Floorp | Ablaze Floorp (x64 en-US) ; Ablaze ; pc | Web browser | Profiles\a.default\cache2\entries\A*300M
Local\Thorium | Thorium ; Alex Frick ; pc | Web browser | User\ Data\Default\{Bookmarks,History} Application\thorium.exe
Local\Google\Picasa2 | | Photo and design | db3\{a,b}.pmp*9M contacts\contacts.xml
Roaming\calibre | calibre 64bit ; Kovid Goyal ; pc | E-books and comics | gui.json plugins\x.zip*2M metadata_sources\a.json
Roaming\foobar2000-v2 | foobar2000 v2.24 (x64) ; Peter Pawlowski ; pc | Music and video | library-v2.0\a*30M config.sqlite
Roaming\AIMP | AIMP ; Artem Izmaylov ; pc | Music and video | AIMP.ini PLS\a.aimppl4
Local\Tidal | TIDAL ; TIDAL Music AS ; pc | Music and video | app-2.38\TIDAL.exe*170M packages\TIDAL-full.nupkg*90M
Roaming\Kodi | Kodi ; XBMC Foundation ; pc | Music and video | userdata\Thumbnails\a\b.jpg*90M addons\packages\x.zip*30M kodi.log
Roaming\stremio | Stremio ; Smart Code OOD ; pc | Music and video | stremio-server\stremio-cache\a\0*900M QtWebEngine\Default\a
Local\Jellyfin\ Media\ Player | Jellyfin Media Player ; Jellyfin ; pc | Music and video | jellyfinmediaplayer.conf QtWebEngine\Default\Cache\a*30M logs\a.log
Roaming\Streamlabs\ Desktop | Streamlabs Desktop 1.17 ; General Workings, Inc. ; pc | Recording and streaming | Cache\Cache_Data\f*90M plugin_config\a SceneCollections\a.json
Local\Medal | Medal ; Medal B.V. ; pc | Recording and streaming | app-4.2\Medal.exe*170M recorder-3\x.dll*30M store\a.json
Roaming\DaVinci\ Resolve | DaVinci Resolve 19 ; Blackmagic Design ; pc | Video editing | Support\logs\a.log*3M Preferences\config.dat
Local\CapCut | CapCut ; Bytedance Pte. Ltd. ; pc | Video editing | Apps\4.0\CapCut.exe*3M User\ Data\Cache\a*900M User\ Data\Projects\a.json
Roaming\kdenlive | Kdenlive ; KDE e.V. ; pc | Video editing | layouts\a.json library\x
Local\Ableton | Ableton Live 12 Suite ; Ableton AG ; pc | Audio tools | Live\ Reports\a*3M Cache\a*90M
Roaming\Ableton | Ableton Live 12 Suite ; Ableton AG ; pc | Audio tools | Live\ 12.1\Preferences\Preferences.cfg Live\ 12.1\Database\a.db*30M
Roaming\MuseScore | MuseScore 4 ; MuseScore ; pc | Audio tools | MuseScore4\session\a.json plugins\a.qml
Local\VoicemodV3 | Voicemod ; Voicemod Inc. ; pc | Audio tools | cache\a*30M Voicemod.log
Roaming\Figma | Figma ; Figma, Inc. ; pc | Photo and design | GPUCache\data_0 Local\ State settings.json DesktopProfile\v1\Cache\f*90M
Local\Figma | Figma ; Figma, Inc. ; pc | Photo and design | app-124\Figma.exe*170M FigmaAgent.exe*9M
Local\darktable | darktable ; darktable team ; pc | Photo and design | cache\mipmaps\a*300M data.db*9M library.db*9M
Roaming\inkscape | Inkscape ; Inkscape ; pc | Photo and design | preferences.xml extensions\a.py
Roaming\Ultimaker\ B.V | UltiMaker Cura 5.9 ; UltiMaker ; pc | 3D and CAD | cura\5.9\cura.cfg cura\5.9\definition_changes\a.cfg
Roaming\PrusaSlicer | PrusaSlicer version 2.9 ; Prusa Research s.r.o. ; pc | 3D and CAD | PrusaSlicer.ini vendor\PrusaResearch.ini*2M
Roaming\OrcaSlicer | OrcaSlicer ; SoftFever ; pc | 3D and CAD | system\a.json*2M log\a.log
Roaming\FreeCAD | FreeCAD 1.0.0 ; FreeCAD Team ; pc | 3D and CAD | user.cfg Mod\a\b.py
Local\Autodesk | Autodesk Fusion ; Autodesk, Inc. ; pc | 3D and CAD | webdeploy\production\a\Fusion360.exe*30M Common\a
Roaming\SumatraPDF | SumatraPDF ; Krzysztof Kowalczyk ; pc | Notes and documents | SumatraPDF-settings.txt sumatrapdfcache\a.png*2M
Local\SumatraPDF | SumatraPDF ; Krzysztof Kowalczyk ; pc | Notes and documents | SumatraPDF.exe*9M sumatrapdfcache\a.png*2M
Roaming\LibreOffice | LibreOffice 24.8.4.2 ; The Document Foundation ; pc | Notes and documents | 4\user\registrymodifications.xcu 4\user\backup\a
Local\Evernote | Evernote 10.105 ; Evernote Corporation ; pc | Notes and documents | conduit-storage\a.sql*90M Logs\a.log
Roaming\Joplin | Joplin 3.1.24 ; Laurent Cozic ; pc | Notes and documents | GPUCache\data_0 Local\ State
Roaming\Todoist | Todoist ; Doist ; pc | Notes and documents | GPUCache\data_0 Local\ State
Roaming\1Password | 1Password ; AgileBits Inc. ; pc | Password manager | logs\a.log settings\settings.json
Local\1Password | 1Password ; AgileBits, Inc. ; pc | Password manager | app\8\1Password.exe*180M data\1password_resources.sqlite*3M
Roaming\KeePassXC | KeePassXC ; KeePassXC Team ; pc | Password manager | keepassxc.ini
Roaming\KeePass | KeePass Password Safe 2.57.1 ; Dominik Reichl ; pc | Password manager | KeePass.config.xml
Local\Proton | Proton VPN ; Proton AG ; pc | VPN | Proton\ VPN\Logs\a.txt*3M
Local\Mullvad\ VPN | Mullvad VPN 2025.2.0 ; Mullvad VPN ; pc | VPN | frontend-main.log gui_settings.json
Roaming\OpenVPN\ Connect | OpenVPN Connect ; OpenVPN Inc. ; pc | VPN | config.json profiles\a.ovpn
Roaming\AVAST\ Software | Avast Free Antivirus ; Gen Digital Inc. ; pc | Security | Avast\log\a.log
Local\AdGuard_Software\Adguard.UI.exe_Url_a | AdGuard ; Adguard Software Limited ; pc | Security | 7\user.config
Local\Nextcloud | Nextcloud ; Nextcloud GmbH ; pc | Cloud storage and sync | logs\a.log
Roaming\Nextcloud | Nextcloud ; Nextcloud GmbH ; pc | Cloud storage and sync | nextcloud.cfg logs\a*9M
Local\Syncthing | | Cloud storage and sync | config.xml cert.pem index-v0.14.0.db\a.ldb*30M
Local\MEGAsync | MEGAsync ; Mega Limited ; pc | Cloud storage and sync | MEGAsync.exe*60M
Local\Mega\ Limited | MEGAsync ; Mega Limited ; pc | Cloud storage and sync | MEGAsync\a.db*30M
Roaming\Transmission | Transmission 4.0.6 ; Transmission Project ; pc | Downloads | settings.json
Local\transmission | Transmission 4.0.6 ; Transmission Project ; pc | Downloads | Torrents\{a,b,c}.torrent*90K Resume\{a,b,c}.resume stats.json
Roaming\uTorrent | uTorrent ; BitTorrent Inc. ; pc | Downloads | {a,b,c,d}.torrent*90K settings.dat uTorrent.exe*2M
Local\JDownloader\ 2 | JDownloader 2 ; AppWork GmbH ; pc | Downloads | JDownloader.jar*5M cfg\a.json jre\bin\java.exe tmp\a*9M
Roaming\WinSCP | WinSCP 6.3.6 ; Martin Prikryl ; pc | Remote access | WinSCP.ini
Roaming\MobaXterm | MobaXterm ; Mobatek ; pc | Remote access | MobaXterm.ini home\a slash\a*30M
Roaming\Parsec | Parsec ; Parsec Cloud Inc. ; pc | Remote access | config.json log.txt
Local\RustDesk | RustDesk ; Purslane Ltd ; pc | Remote access | rustdesk.exe*30M flutter_windows.dll*20M
Roaming\Moonlight\ Game\ Streaming\ Project | Moonlight Game Streaming Client ; Moonlight Game Streaming Project ; pc | Remote access | a.ini
Local\SquirrelTemp | | - | a.log
Local\WinDirStat | WinDirStat ; WinDirStat Team ; pc | System tools | WinDirStat.ini
Roaming\Rainmeter | Rainmeter ; Rainmeter ; pc | System tools | Rainmeter.ini Layouts\a\Rainmeter.ini
Roaming\FlowLauncher | Flow Launcher ; Flow-Launcher Team ; pc | System tools | Plugins\a\main.py Settings\Settings.json Cache\a*3M
Local\FlowLauncher | Flow Launcher ; Flow-Launcher Team ; pc | System tools | app-1.19\Flow.Launcher.exe packages\FlowLauncher-full.nupkg*90M
Roaming\NZXT\ CAM | NZXT CAM 4.70 ; NZXT, Inc. ; pc | Hardware and devices | GPUCache\data_0 Local\ State
Local\Razer | Razer Synapse ; Razer Inc. ; pc | Hardware and devices | RazerAppEngine\User\ Data\Default\{History,Cookies} RazerAppEngine\User\ Data\Cache\f*90M
Local\OpenRGB | | Hardware and devices | OpenRGB.json
Roaming\OpenRGB | OpenRGB ; OpenRGB ; pc | Hardware and devices | OpenRGB.json logs\a.log
Roaming\FanControl | Fan Control ; Rem0o ; pc | Hardware and devices | userConfig.json
Roaming\retroarch | RetroArch 1.19.1 ; libretro ; pc | Emulator | retroarch.cfg saves\a.srm states\a.state*3M cores\{a,b}.dll*9M
Roaming\yuzu | | Emulator | nand\user\save\0\a shader\a*90M log\yuzu_log.txt
Roaming\Cemu | | Emulator | mlc01\usr\save\a settings.xml shaderCache\a*30M
Local\Playnite | Playnite ; Josef Nemec ; pc | Game launcher | Playnite.DesktopApp.exe library\games.db*30M browsercache\a*30M
Roaming\heroic | Heroic 2.16.1 ; Heroic Games Launcher ; pc | Game launcher | GPUCache\data_0 Local\ State store\config.json
Local\GOG.com | GOG GALAXY ; GOG.com ; pc | Game launcher | Galaxy\Configuration\a Galaxy\webcache\a*90M
Local\Ubisoft\ Game\ Launcher | Ubisoft Connect ; Ubisoft ; pc | Game launcher | spool\a*3M logs\a.log
Local\Riot\ Games | VALORANT ; Riot Games, Inc ; riot | Game launcher | Riot\ Client\Logs\a.log*3M Install\ VALORANT\a.log
Local\Overwolf | Overwolf ; Overwolf Ltd. ; pc | Game tools and mods | BrowserCache\Cache\f*90M Extensions\a\x*90M Log\a.log
Roaming\Vortex | Vortex ; Black Tree Gaming Ltd. ; pc | Game tools and mods | downloads\skyrim\a.7z*900M state.v2\a.ldb GPUCache\data_0
Roaming\r2modmanPlus-local | r2modman 3.1.57 ; ebkr ; pc | Game tools and mods | Valheim\profiles\Default\BepInEx\a.dll*9M Valheim\cache\a\b.zip*9M
Local\FortniteGame | Fortnite ; Epic Games, Inc. ; epic | Game (Unreal) | Saved\Config\WindowsClient\GameUserSettings.ini Saved\Demos\a.replay*90M Saved\Logs\a.log
Local\Hogwarts\ Legacy@400 | | Game (Unreal) | Saved\SaveGames\a\b.sav*9M Saved\Config\WindowsNoEditor\Engine.ini
LocalLow\Ludeon\ Studios\RimWorld\ by\ Ludeon\ Studios | RimWorld ; ; steam | Game (Unity) | Player.log Saves\a.rws*30M Config\Prefs.xml
LocalLow\VRChat\VRChat | VRChat ; ; steam | Game (Unity) | Cache-WindowsPlayer\a\b\__data*3G output_log_a.txt Tools\yt-dlp.exe*15M
LocalLow\Colossal\ Order\Cities\ Skylines\ II | | Game (Unity) | Player.log Saves\a.cok*90M .cache\Mods\a*90M
Roaming\StardewValley | Stardew Valley ; ; steam | Game | Saves\Farm_123\Farm_123*3M ErrorLogs\a.txt
Roaming\Factorio | Factorio ; ; steam | Game | saves\a.zip*30M mods\mod-list.json factorio-current.log
Roaming\EldenRing | ELDEN RING ; ; steam | Game | 7656\ER0000.sl2*28M GraphicsConfig.xml
Local\Larian\ Studios\Baldur's\ Gate\ 3 | Baldur's Gate 3 ; ; steam | Game | PlayerProfiles\Public\Savegames\Story\a\b.lsv*9M LevelCache\a*30M
Local\Android | Android Studio ; Google LLC ; pc | Developer tools | Sdk\system-images\a\system.img*3G platform-tools\adb.exe*6M build-tools\34\lib\d8.jar*9M
Local\Temp\ Files | | - | a.txt
Roaming\Sublime\ Text | Sublime Text ; Sublime HQ Pty Ltd ; pc | Code editor | Packages\User\Preferences.sublime-settings Installed\ Packages\a.sublime-package
Roaming\Notepad++ | Notepad++ (64-bit x64) ; Notepad++ Team ; pc | Code editor | config.xml session.xml backup\a
Roaming\Zed | Zed ; Zed Industries ; pc | Code editor | settings.json
Roaming\GitKraken | GitKraken ; GitKraken ; pc | Developer tools | GPUCache\data_0 Local\ State
Local\gitkraken | GitKraken ; GitKraken ; pc | Developer tools | app-10\gitkraken.exe*170M packages\gitkraken-full.nupkg*140M
Roaming\DBeaverData | DBeaver 24.3 ; DBeaver Corp ; pc | Developer tools | workspace6\.metadata\a drivers\maven\maven-central\a.jar*9M
Roaming\MongoDB\ Compass | MongoDB Compass ; MongoDB Inc ; pc | Developer tools | GPUCache\data_0 Local\ State
Roaming\Wireshark | Wireshark 4.4.2 x64 ; The Wireshark developer community ; pc | Developer tools | recent preferences
Local\Arduino15 | Arduino IDE 2.3.4 ; Arduino SA ; pc | Developer tools | packages\arduino\tools\avr-gcc\a*300M package_index.json
Local\Programs\Ollama | Ollama version 0.40.25 ; Ollama ; pc* | AI tools | ollama.exe*30M lib\ollama\cuda_v12\ggml-cuda.dll*900M
Local\AnythingLLMDesktop | AnythingLLM ; Mintplex Labs Inc ; pc | AI models | storage\models\ollama\blobs\sha256-a*4G
Roaming\Claude | Claude ; Anthropic, PBC ; pc | AI tools | GPUCache\data_0 Local\ State claude_desktop_config.json Cache\Cache_Data\f*90M
Local\tts | | AI models | tts_models--en--ljspeech\model.pth*300M
Local\UnrealToolThing | Some Viewer ; Acme ; pc | - | Saved\Config\Windows\Engine.ini Saved\Logs\a.log
Local\cargo-dist | | - | uv\receipt.json
Local\Kingsoft | WPS Office (12.2) ; Kingsoft Corp. ; pc | Notes and documents | WPS\ Office\12.2\office6\wps.exe*9M WPS\ Office\12.2\office6\{a,b}.dll*90M
Roaming\Grammarly | Grammarly for Windows ; Grammarly ; pc | - | a.json
Local\Stardock | Fences 5 ; Stardock Software, Inc. ; pc | System tools | Fences\a.db
Local\SPSS | IBM SPSS Statistics ; IBM Corp ; pc | - | {a,b}.sav*3M a.spv
Roaming\Tor\ Browser | | - | a
Roaming\gnupg | | - | pubring.kbx trustdb.gpg
Local\pyinstaller | | - | bincache00py31264bit\{a,b}.dll*9M
Local\Microsoft\Edge | Microsoft Edge ; Microsoft Corporation ; pc | Web browser | User\ Data\Default\{Bookmarks,History} User\ Data\Default\Cache\f*300M User\ Data\Local\ State
Local\Microsoft\Olk | | - | EBWebView\Default\{History,Favicons} EBWebView\Default\Cache\f*90M logs\a.log
Local\Microsoft\Outlook | | Email | a@b.com.ost*3G RoamCache\a.dat
Roaming\Spotify@500 | | Music and video | prefs Users\a\ad-state-storage.bnk
Local\Discord@500 | | Chat and calls | Update.log
`

const freshShapes2 = `
Roaming\Guilded | Guilded ; Guilded ; pc | Chat and calls | Cache\Cache_Data\f*90M GPUCache\data_0 Local\ State
Local\Viber | Viber ; Viber Media S.a.r.l. ; pc | Chat and calls | Viber.exe*30M QtWebEngineProcess.exe
Roaming\ViberPC | Viber ; Viber Media S.a.r.l. ; pc | Chat and calls | 1555\viber.db*30M 1555\Thumbnails\a*9M config.db
Roaming\HexChat | HexChat ; HexChat ; pc | Chat and calls | hexchat.conf scrollback\a
Roaming\Ferdium | Ferdium ; Ferdium Contributors ; pc | Chat and calls | Partitions\a\IndexedDB\b*90M GPUCache\data_0 Local\ State
Local\eM\ Client | eM Client ; eM Client s.r.o. ; pc | Email | a\b\mail_index.dat*300M main.dat
Roaming\Mailspring | Mailspring ; Foundry 376, LLC ; pc | Email | edgehill.db*90M GPUCache\data_0 Local\ State
Roaming\Waterfox | Waterfox (x64 en-US) ; BrowserWorks ; pc | Web browser | Profiles\a\places.sqlite*5M Profiles\a\sessionstore-backups\a
Local\Chromium | Chromium ; The Chromium Authors ; pc | Web browser | User\ Data\Default\{Bookmarks,History} Application\chrome.exe
Local\Maxthon | Maxthon ; Maxthon Ltd ; pc | Web browser | User\ Data\Default\{History,Bookmarks} Application\Maxthon.exe
Local\DuckDuckGo | DuckDuckGo ; DuckDuckGo ; pc | Web browser | EBWebView\Default\{History,Bookmarks} a.log
Roaming\MusicBee | MusicBee ; Steven Mayall ; pc | Music and video | InternalCache\a*30M MusicBee3Settings.ini
Local\MusicBee | MusicBee ; Steven Mayall ; pc | Music and video | InternalCache\a*30M
Roaming\Winamp | Winamp ; Winamp SA ; pc | Music and video | winamp.ini Plugins\ml\a.dat
Roaming\MediaMonkey5 | MediaMonkey 2024 ; Ventis Media Inc. ; pc | Music and video | MM5.DB*30M
Roaming\Mp3tag | Mp3tag v3.27 ; Florian Heidenreich ; pc | Audio tools | config\a.ini data\a.mta
Local\Deezer | Deezer 6.0 ; Deezer SA ; pc | Music and video | Deezer.exe*170M
Roaming\Plexamp | Plexamp 4.11 ; Plex, Inc. ; pc | Music and video | GPUCache\data_0 Local\ State
Roaming\OpenShot | OpenShot Video Editor version 3.2.1 ; OpenShot Studios, LLC ; pc | Video editing | a.settings
Roaming\Shotcut | Shotcut ; Meltytech ; pc | Video editing | a.log presets\a
Local\Meltytech | Shotcut ; Meltytech ; pc | Video editing | Shotcut\shotcut-log.txt Shotcut\db.sqlite3*3M
Roaming\XnView | XnView MP ; Gougelet Pierre-e ; pc | Photo and design | xnview.ini Thumb.db*30M
Local\IrfanView | IrfanView 4.70 ; Irfan Skiljan ; pc | Photo and design | i_view64.ini
Roaming\FastStone | FastStone Image Viewer 7.8 ; FastStone Soft ; pc | Photo and design | FSIV\a.db*9M
Roaming\Affinity | Affinity Photo 2 ; Serif Europe Ltd ; pc | Photo and design | Photo\2.0\user\a.dat*30M
Roaming\draw.io | draw.io 26.0 ; JGraph ; pc | Photo and design | GPUCache\data_0 Local\ State
Roaming\Bambu\ Studio | Bambu Studio ; BambuLab ; pc | 3D and CAD | BambuStudio.conf system\BBL\a.json*9M log\a.log
Roaming\OpenSCAD | OpenSCAD ; The OpenSCAD Developers ; pc | 3D and CAD | a.ini
Roaming\SketchUp | SketchUp 2024 ; Trimble, Inc. ; pc | 3D and CAD | SketchUp\ 2024\SketchUp\Plugins\a.rb
Roaming\Logseq | Logseq 0.10.9 ; Logseq ; pc | Notes and documents | GPUCache\data_0 Local\ State
Roaming\StandardNotes | Standard Notes 3.195 ; Standard Notes ; pc | Notes and documents | GPUCache\data_0
Roaming\Typora | Typora 1.9 ; typora.io ; pc | Notes and documents | themes\a.css draftsRecover\a profile.data
Local\Foxit\ Software\Foxit\ PDF\ Reader | Foxit PDF Reader ; Foxit Software Inc. ; pc | Notes and documents | a.db
Roaming\Dashlane | Dashlane ; Dashlane, Inc. ; pc | Password manager | a.db
Roaming\Enpass | Enpass ; Enpass Technologies Inc. ; pc | Password manager | a.db
Local\ExpressVPN | ExpressVPN ; ExpressVPN ; pc | VPN | a.log
Local\Surfshark | Surfshark ; Surfshark ; pc | VPN | a.log Surfshark.exe_Url_a\user.config
Local\WireGuard | WireGuard ; WireGuard LLC ; pc | VPN | a.log
Local\ZeroTier | ZeroTier One ; ZeroTier, Inc. ; pc | VPN | a.log networks.d\a
Local\Bitdefender | Bitdefender Antivirus Free ; Bitdefender ; pc | Security | a.log
Local\FreeFileSync | FreeFileSync ; FreeFileSync.org ; pc | Cloud storage and sync | a.log
Roaming\FreeFileSync | FreeFileSync ; FreeFileSync.org ; pc | Cloud storage and sync | GlobalSettings.xml Logs\a.html
Roaming\pCloud | pCloud Drive ; pCloud AG ; pc | Cloud storage and sync | data.db*30M
Local\Duplicati | Duplicati ; Duplicati Team ; pc | Backup | a.sqlite*90M control_dir_v2\a
Local\Macrium | Macrium Reflect ; Paramount Software UK Ltd ; pc | Backup | a.log
Roaming\deluge | Deluge 2.1.1 ; Deluge Team ; pc | Downloads | state\{a,b,c}.torrent*90K state\torrents.fastresume core.conf
Local\Motrix | Motrix ; AGALWOOD ; pc | Downloads | a.json
Roaming\Motrix | Motrix 1.8.19 ; AGALWOOD ; pc | Downloads | GPUCache\data_0 Local\ State system.json
Roaming\Termius | Termius ; Termius Corporation ; pc | Remote access | GPUCache\data_0 IndexedDB\a\b*9M Local\ State
Roaming\mRemoteNG | mRemoteNG ; Next Generation Software ; pc | Remote access | confCons.xml
Local\RealVNC | RealVNC Viewer 7.13 ; RealVNC ; pc | Remote access | vncviewer.log
Roaming\Ditto | Ditto ; Scott Brogden ; pc | System tools | Ditto.db*30M
Roaming\ShareX | ShareX ; ShareX Team ; pc | Recording and streaming | a.json
Local\TreeSize | TreeSize Free V4.7 ; JAM Software ; pc | System tools | a.xml
Roaming\TeraCopy | TeraCopy ; Code Sector ; pc | System tools | a.db
Local\Revo\ Uninstaller | Revo Uninstaller 2.5.7 ; VS Revo Group, Ltd. ; pc | System tools | a.log
Roaming\Lively\ Wallpaper | Lively Wallpaper ; rocksdanister ; pc | System tools | Library\a\b.mp4*90M
Local\SignalRgb | SignalRGB ; WhirlwindFX ; pc | Hardware and devices | app-2.4\SignalRgb.exe*3M cache\a*30M
Local\Elgato | Elgato Stream Deck ; Elgato Systems GmbH ; pc | Hardware and devices | a.log
Roaming\Elgato | Elgato Stream Deck ; Elgato Systems GmbH ; pc | Hardware and devices | StreamDeck\Plugins\a\b.exe*30M StreamDeck\ProfilesV2\a.json
Roaming\duckstation | | Emulator | settings.ini cache\a*3M memcards\a.mcd
Local\DuckStation | | Emulator | cache\vulkan_shaders.bin*30M
Roaming\Ryujinx | | Emulator | bis\user\save\0\a games\a\cache\shader\b*300M Config.json
Roaming\itch | itch ; Itch Corp ; pc | Game launcher | db\butler.db*9M broth\a.exe*30M GPUCache\data_0 Local\ State
Roaming\ATLauncher | ATLauncher ; ATLauncher ; pc | Game launcher | instances\A\saves\W\region\r.0.0.mca*8M libraries\a.jar*9M
Local\Bethesda.net\ Launcher | | Game launcher | a.log
Roaming\ModrinthApp | Modrinth App ; Modrinth ; pc | Game launcher | profiles\A\saves\W\region\r.0.0.mca*8M caches\a*90M
Local\Nexus\ Mods | Mod Organizer 2 ; Mod Organizer 2 Team ; pc | Game tools and mods | a.log
Local\ModOrganizer | Mod Organizer 2 ; Mod Organizer 2 Team ; pc | Game tools and mods | Skyrim\mods\a\b.bsa*900M Skyrim\profiles\Default\saves\a.ess*9M
Local\Subnautica2@300 | | Game (Unreal) | Saved\SaveGames\a.sav*3M Saved\Config\Windows\a.ini
LocalLow\Unknown\ Worlds\Subnautica | | Game (Unity) | Player.log Subnautica\SavedGames\a.zip*9M saves\b
LocalLow\Bohemia\DayZ | | - | a.log
Local\DayZ | DayZ ; ; xbox | Game | a.RPT*3M DayZ_x64.ADM
Local\CD\ Projekt\ Red\Cyberpunk\ 2077 | Cyberpunk 2077 ; CD PROJEKT RED ; gog | Game | UserSettings.json
Local\Diablo\ IV | Diablo IV ; Blizzard Entertainment, Inc. ; bnet | Game | a.log
Local\Hearthstone | Hearthstone ; Blizzard Entertainment ; bnet | Game | Logs\a.log
Roaming\azuredatastudio | Azure Data Studio ; Microsoft Corporation ; pc | Code editor | User\workspaceStorage\a\b*3M User\globalStorage\a
Roaming\Windsurf | Windsurf (User) ; Codeium ; pc | Code editor | User\workspaceStorage\a\b*3M User\globalStorage\a
Roaming\HeidiSQL | HeidiSQL 12.8 ; Ansgar Becker ; pc | Developer tools | a.ini Backups\a.sql
Local\Fork | Fork ; Fork ; pc | Developer tools | app-2.4\Fork.exe*9M gitInstance\2.45\bin\git.exe*3M
Local\Atlassian | Sourcetree ; Atlassian ; pc | Developer tools | SourceTree\a.log
Roaming\Bruno | Bruno 1.39 ; Anoop M D ; pc | Developer tools | GPUCache\data_0 Local\ State
Roaming\Lens | Lens ; Mirantis, Inc. ; pc | Developer tools | GPUCache\data_0 Local\ State
Roaming\Msty | Msty ; CloudStack, LLC ; pc | AI models | models\blobs\sha256-a*4G GPUCache\data_0
Local\Pinokio | Pinokio ; cocktailpeanut ; pc | AI tools | a.log
Local\LocalSend | LocalSend ; Tien Do Nam ; pc | - | a.log
Roaming\org.localsend | LocalSend ; Tien Do Nam ; pc | - | shared_preferences.json
Roaming\Anki2 | Anki ; Ankitects Pty Ltd ; pc | - | User\ 1\collection.anki2*30M User\ 1\collection.media\a.mp3*30M
Local\DBG | | - | a.pdb*30M
Local\IsolatedStorage | | - | a\b
Roaming\com.example.mystery | | - | EBWebView\Default\History a.json
Local\GeForceNOW | NVIDIA GeForce NOW ; NVIDIA Corporation ; pc | - | CEF\Cache\a*30M a.log
Local\cache-tool | | - | GPUCache\data_0*30M a.log
Roaming\RenPy | | - | My\ Novel-123\1-1-LT1.save*300K My\ Novel-123\persistent
`

func TestKindsOnRealFolderShapes(t *testing.T) {
	for _, set := range []struct {
		name, shapes string
		right        int
	}{{"known", knownShapes, 77}, {"fresh", freshShapes, 78}, {"fresh 2", freshShapes2, 43}} {
		right, wrong, none, blank, report := checkShapes(t, set.shapes)
		t.Logf("%s: %d right, %d wrong, %d untagged, %d with nothing to say\n%s", set.name, right, wrong, none, blank, report)
		if wrong > 0 {
			t.Errorf("%s: %d wrong tags. A wrong tag is worse than none.", set.name, wrong)
		}
		if right < set.right {
			t.Errorf("%s: only %d right, was at least %d", set.name, right, set.right)
		}
	}
}
