package main

import "strings"

// ---- Kinds of app ----
//
// A kind is the short tag on a folder's card, such as Tools (Python) or Web browser. It
// only describes the folder. Nothing about whether a folder is in use, left over or safe
// to remove looks at it.

const (
	kindPython    = "Tools (Python)"
	kindNode      = "Tools (Node.js)"
	kindDotNet    = "Tools (.NET)"
	kindJava      = "Tools (Java)"
	kindRust      = "Tools (Rust)"
	kindGo        = "Tools (Go)"
	kindDocker    = "Tools (Docker)"
	kindWSL       = "Linux (WSL)"
	kindEditor    = "Code editor"
	kindDev       = "Developer tools"
	kindGameDev   = "Game making"
	kindModels    = "AI models"
	kindAI        = "AI tools"
	kindGame      = "Game"
	kindUnity     = "Game (Unity)"
	kindUnreal    = "Game (Unreal)"
	kindLauncher  = "Game launcher"
	kindGameTools = "Game tools and mods"
	kindEmulator  = "Emulator"
	kindBrowser   = "Web browser"
	kindChat      = "Chat and calls"
	kindEmail     = "Email"
	kindMedia     = "Music and video"
	kindRecording = "Recording and streaming"
	kindAudio     = "Audio tools"
	kindVideoEdit = "Video editing"
	kindDesign    = "Photo and design"
	kind3D        = "3D and CAD"
	kindOffice    = "Notes and documents"
	kindReading   = "E-books and comics"
	kindPasswords = "Password manager"
	kindVPN       = "VPN"
	kindSecurity  = "Security"
	kindCloud     = "Cloud storage and sync"
	kindBackup    = "Backup"
	kindDownloads = "Downloads"
	kindRemote    = "Remote access"
	kindVM        = "Virtual machines"
	kindHardware  = "Hardware and devices"
	kindSystem    = "System tools"
	kindShaders   = "Graphics cache"
)

// kindFamily groups kinds that describe the same thing with more or less detail, so
// Developer tools and Tools (Python) back each other up. A kind not listed is its own.
var kindFamily = map[string]string{
	kindPython: kindDev, kindNode: kindDev, kindDotNet: kindDev, kindJava: kindDev, kindRust: kindDev, kindGo: kindDev,
	kindDocker: kindDev, kindEditor: kindDev, kindModels: kindAI, kindUnity: kindGame, kindUnreal: kindGame, kindWSL: kindVM,
}

func family(kind string) string {
	if f := kindFamily[kind]; f != "" {
		return f
	}
	return kind
}

// kindWords says which words point to a kind. Tags are matched whole. Phrases are looked
// for in a sentence, and they're picky on purpose: "opens in your browser" doesn't make
// something a web browser.
type kindWords struct {
	kind    string
	tags    string // separated by spaces
	phrases string // separated by |
}

var kindTable = []kindWords{
	{kindPython, "pip pypi conda anaconda miniconda virtualenv", "python package|python project|python distribution|python version|python interpreter|python programming language|python is a programming language|python environment|python environments"},
	{kindNode, "nodejs node.js npm nvm yarn pnpm node-js", "node js|node version|javascript runtime|javascript package manager|package manager for javascript|npm client"},
	{kindDotNet, "nuget dotnet-sdk .net-sdk", "net sdk|net runtime|nuget package"},
	{kindJava, "jdk jre openjdk jvm maven gradle", "openjdk|java development kit|java runtime|java se|build of openjdk|java platform"},
	{kindRust, "rustup cargo rustc", "rust toolchain|rust programming language"},
	{kindGo, "golang-sdk", "go programming language"},
	{kindDocker, "docker docker-desktop docker-compose", "docker desktop|manage docker|docker containers|docker images|containerized applications"},
	{kindEditor, "ide code-editor vscode visual-studio-code text-editor integrated-development-environment texteditor source-code-editor", "code editor|source code editor|text editor|integrated development environment|ide for|javascript ide|python ide|java ide|programming editor|code editing|the ide"},
	{kindDev, "git github version-control git-client sql database-client database-management api-client rest-client compiler debugger devops kubernetes k8s sdk cli-tool programming-language mysql postgresql mongodb terraform developer-tool developer-tools", "git client|git gui|gui for git|version control|database tool|database client|database management|database manager|sql client|api client|api development|api platform|api testing|programming language|for developers|developer tool|developer tools|kubernetes|software development kit|command line tools|compiler|infrastructure as code|build automation|package manager|build system"},
	{kindGameDev, "game-engine game-development gamedev game-dev game-maker", "game engine|game development|create games|make games|develop games|game creation|game developers"},
	{kindAI, "llm large-language-model large-language-models ai-assistant chatgpt local-llm local-ai ollama stable-diffusion machine-learning generative-ai chatbot claude-code codex coding-agent ai-agents ai-agent", "large language model|large language models|language models|ai assistant|ai chat|local ai|run llms|local llms|ai models|chatgpt|stable diffusion|ai agent|ai agents|coding agent|coding agents|ai coding|claude code|generative ai"},
	{kindGame, "game videogame video-game video-games videogames", "a game|game where|puzzle game|strategy game|racing game|action game|adventure game|arcade game|sandbox game|rhythm game|card game|board game|multiplayer game|simulation game|video game|platform game|shooter|roguelike|mmorpg|battle royale|role playing game|chess game"},
	{kindLauncher, "game-launcher games-launcher game-store games-store game-library minecraft-launcher game-platform gamelauncher", "game launcher|games launcher|minecraft launcher|launcher for minecraft|game store|games store|game library|gaming platform|launcher for games|game libraries|game library manager|epic games launcher|playing discussing and creating games|digital distribution|game client"},
	{kindGameTools, "mod-manager modding game-mod mods mod trainer cheats overlay game-booster in-game-overlay speedrun controller-mapper", "mod manager|mods for|mod loader|manage mods|mods and addons|game mods|modding|game trainer|trainers|in game overlay|game overlay|gaming overlay|speedrun|addons for|mods manager"},
	{kindEmulator, "emulator emulation console-emulator game-emulator android-emulator", "emulator|emulates|emulation"},
	{kindBrowser, "web-browser webbrowser internet-browser", "web browser|internet browser|browser that|private browser|privacy browser|secure browser|fast browser|browser for windows|browser built|browser designed|chromium based browser|chromium browser|firefox based browser|browsing experience|browse the web|a browser"},
	{kindChat, "chat messaging messenger instant-messaging im voice-chat video-conferencing conferencing video-conference voip meetings instant-messenger voice-conferencing communicate communication comunication talk meeting conference irc videoconferencing", "messaging app|messenger|instant messaging|instant messenger|voice chat|video calls|video calling|text chat|video conferencing|team communication|messaging service|chat client|chat app|voip|irc client|team chat|video meetings|online meetings|communication platform|communicate with|matrix client|telegram client|discord client|voice and text"},
	{kindEmail, "email e-mail mail-client email-client", "email client|mail client|e mail client|email app|mail app|email application|mail application|email and calendar"},
	{kindMedia, "music-player media-player video-player music-streaming audio-player mediaplayer musicplayer movies tv-shows media-server podcast podcasts songs playlist playlists movie-player musicstreaming anime", "music player|media player|video player|audio player|music streaming|streaming music|media server|media center|podcast|podcasts|podcast player|movies|music you|all the music|listen to|music library|music app|music service|youtube music|music client|songs"},
	{kindRecording, "screen-recorder screen-recording live-streaming livestreaming game-recorder broadcasting obs screencast video-recording live-stream", "screen recorder|screen recording|video recording|live streaming|live stream|livestream|streaming software|record your screen|record gameplay|broadcast"},
	{kindAudio, "daw digital-audio-workstation audio-editor soundboard voice-changer music-production vst audio-editing equalizer synthesizer music-notation midi", "digital audio workstation|audio editor|audio editing|voice changer|soundboard|music production|equalizer|audio workstation|music making|sound editor|audio plugin|audio mixer|audio plugins|record and edit audio|music notation|synthesizer|virtual instruments"},
	{kindVideoEdit, "video-editor video-editing video-converter transcoding video-encoder transcoder transcode video-transcoder nle subtitle-editor", "video editor|video editing|video converter|video transcoder|edit videos|convert video|editing videos|video encoder|convert videos|subtitle editor|converting video|video conversion|transcoder"},
	{kindDesign, "image-editor photo-editor image-editing photo-editing image-viewer photo-viewer drawing paint painting graphic-design photo-management illustration picture-viewer photo photos picture photography raster-graphics vector-graphics digital-painting vector-graphics-editor prototyping ui-design figma", "image editor|photo editor|image editing|photo editing|image viewer|photo viewer|graphics editor|digital painting|vector graphics|painting program|drawing app|design tool|photo management|raw photo|picture viewer|interface design|edit photos|image manipulation|drawing program|photo and image|graphic design|painting software|photo organizer|photography workflow|raw developer|illustration"},
	{kind3D, "cad 3d modeling render vfx 3d-modeling 3d-printing 3d-printer slicer 3d-modelling cam computer-aided-design 3d-viewer bim 3d-graphics 3d-animation", "3d modeling|3d modeler|3d printing|3d printer|3d printers|3d creation|cad software|computer aided design|slicer|cad program|3d cad|3d modelling|3d computer graphics|2d and 3d|3d design|3d models"},
	{kindOffice, "note-taking notes office pdf pdf-reader pdf-viewer pdf-editor word-processor spreadsheet spreadsheets knowledge-base todo to-do todo-list note-taking-app office-suite markdown-editor markdown notetaking mind-map mindmap latex to-do-list notebook", "note taking|notes app|taking notes|office suite|pdf reader|pdf editor|pdf viewer|word processor|spreadsheet|knowledge base|to do list|todo list|markdown editor|markdown viewer|mind mapping|mind map|your notes|pdf files|pdf documents|note app|notes and|latex editor|documents spreadsheets|task manager and to|document editor|connected workspace"},
	{kindReading, "ebook e-book ebook-reader epub comic comics ebooks manga comic-reader e-reader ebook-manager comic-book", "e book|ebook|ebooks|e books|comic|manga|epub"},
	{kindPasswords, "password-manager password passwords password-vault passwordmanager", "password manager|password safe|password vault|passwords safe|store your passwords|password management|manage passwords|manage your passwords|your passwords"},
	{kindVPN, "vpn vpn-client wireguard openvpn virtual-private-network", "vpn|virtual private network|wireguard"},
	{kindSecurity, "antivirus anti-virus anti-malware malware firewall malware-removal antimalware anti-spyware virus-scanner ad-blocker adblock adblocker", "antivirus|anti virus|anti malware|malware|firewall|ad blocker|ad blocking|block ads|endpoint protection|spyware"},
	{kindCloud, "cloud-storage cloud-drive file-sync file-synchronization netdisk online-storage cloud-sync file-hosting", "cloud storage|file sync|sync files|synchronize files|file synchronization|file hosting|store and share files|syncs files|sync your files|cloud drive|file synchronisation|files in sync"},
	{kindBackup, "backup backups disk-imaging disk-cloning backup-software backup-tool", "backup software|backup solution|backup tool|backup program|backup client|back up your|disk imaging|backups|backup and recovery|backup app|disk cloning"},
	{kindDownloads, "torrent bittorrent torrent-client bittorrent-client download-manager downloader torrents video-downloader youtube-downloader p2p-client", "bittorrent|torrent client|download manager|torrents|video downloader|youtube downloader|download videos|downloader|download accelerator"},
	{kindRemote, "remote-desktop remote-access remote-control rdp vnc ssh-client terminal-emulator remote-support ssh telnet", "remote desktop|remote access|remote control|ssh client|remote support|vnc|remotely|telnet|terminal emulator"},
	{kindVM, "virtual-machine virtualization hypervisor virtual-machines vmware virtualbox vm", "virtual machine|virtual machines|virtualization|hypervisor|virtualizer"},
	{kindHardware, "driver drivers rgb rgb-lighting firmware fan-control peripherals gpu-driver printer-driver overclocking webcam headset gaming-mouse graphics-driver display-driver rgb-control", "device driver|graphics driver|drivers|driver for|rgb lighting|firmware|fan control|fan speed|your keyboard|your mouse|peripherals|gaming gear|overclocking|configure your|printer|webcam|usb driver"},
	{kindSystem, "file-manager system-monitor uninstaller disk-usage disk-cleanup cleaner disk-cleaner launcher-app window-manager clipboard-manager file-archiver archiver file-explorer system-utility disk-space system-information task-manager app-launcher wallpaper tweaks clipboard system-tools customization compression unzip zip 7z benchmark benchmarking", "file manager|system monitor|uninstaller|disk usage|disk space|clipboard manager|window manager|tiling window|file archiver|desktop customization|taskbar|start menu|file search|file explorer|duplicate files|system information|system cleaner|system utility|system utilities|windows utilities|power users|clean up your|compress and|archive manager|wallpaper|wallpapers|benchmark|hard drive|disk space analyzer|clipboard history|file compression|optimize your pc|search files|locate files|files and folders by name|desktop search|registry|keystroke launcher|application launcher|app launcher"},
}

// broader is the kinds that give way when a more exact one shows up in the same words. A
// game launcher is tagged "game" too, and an emulator plays games without being one.
var broader = map[string][]string{
	kindGame:     {kindLauncher, kindGameTools, kindEmulator, kindGameDev, kindChat, kindRecording, kindRemote, kindHardware, kindBrowser, kindVPN, kindSystem, kindMedia, kindCloud, kindBackup, kindAI, kindDev, kindEditor, kindDesign, kind3D, kindAudio, kindDownloads, kindSecurity, kindReading, kindVideoEdit, kindOffice, kindVM},
	kindDev:      {kindPython, kindNode, kindDotNet, kindJava, kindRust, kindGo, kindDocker, kindEditor, kindAI, kindGameDev, kindVM},
	kindDocker:   {kindEditor},
	kindPython:   {kindEditor, kindAI},
	kindJava:     {kindEditor},
	kindNode:     {kindEditor},
	kindEmulator: {kindRemote},
	kindReading:  {kindOffice}, // plenty of PDF readers open e-books too
}

var tagKind, phraseKind = buildKindWords()

func buildKindWords() (map[string]string, map[string]string) {
	tags, phrases := map[string]string{}, map[string]string{}
	for _, k := range kindTable {
		for _, t := range strings.Fields(k.tags) {
			tags[strings.ReplaceAll(t, "-", "")] = k.kind
		}
		for _, p := range strings.Split(k.phrases, "|") {
			phrases[p] = k.kind
		}
	}
	return tags, phrases
}

// exactTags name a kind of app outright, so one of them says as much as two looser ones.
var exactTags = wordSet(`web-browser file-sync cloud-storage password-manager vpn game-launcher media-player music-player
	video-player email-client mail-client text-editor code-editor screen-recorder bittorrent-client torrent-client remote-desktop
	photo-editor image-editor video-editor antivirus emulator ebook-reader daw digital-audio-workstation download-manager
	media-server office-suite mod-manager git-client database-client`)

func wordSet(s string) map[string]bool {
	out := map[string]bool{}
	for _, w := range strings.Fields(strings.ReplaceAll(s, "-", "")) {
		out[w] = true
	}
	return out
}

// kindFromTags picks the kind a list of tags points to, or "" when they point to several.
// It also says how strongly they agree.
func kindFromTags(tags []string) (string, int) {
	hits := map[string]int{}
	seen := map[string]bool{} // cloud-storage and cloudstorage are one tag
	for _, t := range tags {
		t = strings.NewReplacer(" ", "", "-", "").Replace(strings.ToLower(t))
		if k := tagKind[t]; k != "" && !seen[t] {
			hits[k]++
			if exactTags[t] {
				hits[k]++
			}
		}
		seen[t] = true
	}
	if (seen["game"] || seen["games"] || seen["gaming"]) && (seen["launcher"] || seen["store"] || seen["marketplace"]) {
		hits[kindLauncher] += 2 // a shop or launcher for games, not a game
	}
	k := clearest(hits)
	return k, hits[k]
}

// kindFromText picks the kind a description points to, or "" when it points to several.
func kindFromText(s string) string {
	words := strings.FieldsFunc(strings.ToLower(s), func(r rune) bool {
		return !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9')
	})
	hits := map[string]int{}
	seen := map[string]bool{}
	for i := range words {
		p := ""
		for n := 0; n < 5 && i+n < len(words); n++ {
			if n > 0 {
				p += " "
			}
			p += words[i+n]
			if k := phraseKind[p]; k != "" && !seen[p] {
				seen[p] = true
				hits[k]++
			}
		}
	}
	return clearest(hits)
}

func clearest(hits map[string]int) string {
	var giveWay []string
	for wide, exact := range broader {
		for _, k := range exact {
			if hits[k] > 0 {
				giveWay = append(giveWay, wide)
				break
			}
		}
	}
	for _, k := range giveWay {
		delete(hits, k)
	}
	best, most, tie := "", 0, false
	for k, n := range hits {
		switch {
		case n > most:
			best, most, tie = k, n, false
		case n == most:
			tie = true
		}
	}
	if tie {
		return ""
	}
	return best
}
