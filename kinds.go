package main

import (
	"path/filepath"
	"strings"
	"sync"
)

// ---- Working out a folder's kind ----
//
// Clues come from three places: what's inside the folder, a trimmed copy of Microsoft's
// public winget app list that's built into FolderTrace, and what programs say about
// themselves. Contents that only one kind of app leaves behind can settle it alone.
// Anything weaker needs a second clue that agrees. When clues disagree there's no tag,
// because a wrong one is worse than none.

type kindClue struct {
	kind   string
	strong bool   // enough by itself
	votes  int    // how many separate clues a weak one is worth
	backs  bool   // backs up other clues but never argues with them
	from   string // for the report
}

const (
	fromInside  = "the files inside"
	fromList    = "Microsoft's public app list"
	fromProgram = "what its program says about itself"
	fromLibrary = "your game libraries"
	fromName    = "FolderTrace's built-in list"
)

// setKind sets f.Kind. It runs after the label is decided and never changes it.
func setKind(f *Folder, inv *Inventory) {
	f.Kind, f.KindFrom = "", ""
	if f.Loose || (f.kb != nil && f.kb.Shared && !f.kb.Cache) {
		return // Windows' own folders and ones several programs share
	}
	if p := norm(parentName(f)); p == "temp" || p == "temporary" {
		return
	}
	var clues []kindClue
	known := ""
	if f.kb != nil {
		known = f.kb.Kind
		if known == "" && strings.HasSuffix(f.kb.Owner, "emulator)") {
			known = kindEmulator
		}
	}
	if known != "" {
		clues = append(clues, kindClue{kind: known, strong: true, from: fromName})
	}
	clues = append(clues, f.inside.clues(f)...)
	if f.Verdict != VerdictWindows && known == "" {
		clues = append(clues, libraryClue(f, inv)...)
		clues = append(clues, listClue(f)...)
		clues = append(clues, programClue(f)...)
	}
	f.Kind, f.KindFrom = decideKind(clues)
}

// outranks is the one kind of disagreement that has a known answer: programs that hold
// games look like games from the inside, without being one.
var outranks = map[string]string{kindLauncher: kindGame, kindGameTools: kindGame, kindEmulator: kindGame}

func decideKind(clues []kindClue) (kind, from string) {
	strong, weak := map[string]bool{}, map[string]int{}
	for _, c := range clues {
		if c.strong {
			strong[family(c.kind)] = true
		} else if !c.backs {
			weak[family(c.kind)] += c.votes
		}
	}
	for _, c := range clues {
		if c.backs && weak[family(c.kind)] > 0 {
			weak[family(c.kind)] += c.votes
		}
	}
	for holder, held := range outranks {
		if strong[holder] || weak[holder] >= 2 {
			delete(strong, held)
			delete(weak, held)
		}
	}
	if len(strong) > 1 {
		delete(strong, kindShaders) // an emulator or game that keeps a big graphics cache
	}
	best := ""
	if len(strong) > 0 {
		if len(strong) > 1 {
			return "", ""
		}
		for k := range strong {
			best = k
		}
		for k, n := range weak {
			if k != best && n >= 2 {
				return "", ""
			}
		}
	} else {
		if len(weak) != 1 {
			return "", ""
		}
		for k, n := range weak {
			if n < 2 {
				return "", ""
			}
			best = k
		}
	}
	// Use the most exact name the clues agree on: Tools (Python) over Developer tools.
	// Strong clues choose first.
	exact := func(onlyStrong bool) string {
		found := ""
		for _, c := range clues {
			if family(c.kind) != best || c.kind == best || (onlyStrong && !c.strong) {
				continue
			}
			if found != "" && found != c.kind {
				return best
			}
			found = c.kind
		}
		return found
	}
	kind = exact(true)
	if kind == "" {
		kind = exact(false)
	}
	if kind == "" {
		kind = best
	}
	var names []string
	for _, c := range clues {
		if family(c.kind) == best && !strings.Contains(strings.Join(names, "|"), c.from) {
			names = append(names, c.from)
		}
	}
	return kind, strings.Join(names, " and ")
}

// ---- Clue 1: what's inside ----

// Marks are things a file's path can show. Each file adds its size to the marks it has,
// so a kind can be judged by how much of the folder looks that way.
const (
	markPyPackage = iota // installed Python packages
	markPyCache          // a Python package manager's download cache
	markUVCache          // uv's own cache folders
	markPyInstall        // the folders of a Python install
	markPyExe
	markNodeCache  // npm, Yarn or pnpm downloads
	markNpmList    // package lists fetched from npm
	markNodeGlobal // npm's global packages
	markNodeOwn    // Node.js versions and build headers
	markNuGet      // NuGet packages
	markMaven      // Gradle and Maven packages
	markJDK        // a Java install
	markCrate      // Rust packages and toolchains
	markGoBuild    // Go's build cache
	markDocker     // Docker's disks
	markDisk       // a Linux disk for WSL
	markModel      // AI model files
	markEditor     // Visual Studio Code and editors built from it
	markJetBrains  // JetBrains' editors
	markChromium   // Chromium or Electron data
	markWebView    // a browser window inside some other app
	markBookmarks  // things only a real Chromium browser keeps
	markHistory
	markPlaces // Firefox's bookmarks and history
	markSession
	markMail     // a mail program's messages
	markUnity    // Unity's log or player
	markUnreal   // Unreal's Saved folder
	markUEEditor // Unreal's own editor
	markGameSave // Unreal's save folder
	markRegion   // Minecraft worlds
	markTorrent
	markShader
	markCount
)

type tally struct {
	files int
	bytes int64
}

// insides counts the marks found while a folder is measured. It needs no second pass
// and opens nothing.
type insides struct {
	all     tally
	marks   [markCount]tally
	rootExe bool // a program sits at the top of the folder
}

func bit(m int) uint64 { return 1 << uint(m) }

var dirMarks = map[string]uint64{
	"site-packages": bit(markPyPackage), "__pycache__": bit(markPyPackage), "conda-meta": bit(markPyPackage),
	"http-v2": bit(markPyCache), "selfcheck": bit(markPyCache), "pypoetry": bit(markPyCache),
	"_cacache": bit(markNodeCache), "corepack": bit(markNodeCache), "registry.npmjs.org": bit(markNpmList),
	"v3-cache": bit(markNuGet), "plugins-cache": bit(markNuGet),
	"modules-2": bit(markMaven), "jars-9": bit(markMaven),
	"workspacestorage": bit(markEditor), "vcs-log": bit(markJetBrains), "compile-server": bit(markJetBrains), "codestyles": bit(markJetBrains),
	"gpucache": bit(markChromium), "code cache": bit(markChromium), "blob_storage": bit(markChromium), "session storage": bit(markChromium),
	"ebwebview": bit(markWebView), "webview2": bit(markWebView), "qtwebengine": bit(markWebView), "htmlcache": bit(markWebView),
	"cef": bit(markWebView), "cefcache": bit(markWebView), "webcache2": bit(markWebView), "cef_cache": bit(markWebView),
	"sessionstore-backups": bit(markSession), "imapmail": bit(markMail),
	"windowseditor": bit(markUEEditor), "savegames": bit(markGameSave),
	"shadercache": bit(markShader), "dxcache": bit(markShader), "glcache": bit(markShader), "dxccache": bit(markShader), "vkcache": bit(markShader),
	"d3dscache": bit(markShader), "ogl cache": bit(markShader), "oglcache": bit(markShader),
}

var extMarks = map[string]uint64{
	".whl": bit(markPyCache), ".pyc": bit(markPyPackage), ".pyd": bit(markPyPackage), ".conda": bit(markPyCache),
	".pom": bit(markMaven), ".crate": bit(markCrate), ".rlib": bit(markCrate), ".ost": bit(markMail), ".pst": bit(markMail),
	".mca": bit(markRegion), ".torrent": bit(markTorrent), ".fastresume": bit(markTorrent),
}

var baseMarks = map[string]uint64{
	".yarn-metadata.json": bit(markNodeCache), ".yarn-tarball.tgz": bit(markNodeCache),
	".nupkg.metadata": bit(markNuGet), "idea64.exe.vmoptions": bit(markJetBrains),
	"bookmarks": bit(markBookmarks), "bookmarks.bak": bit(markBookmarks), "history": bit(markHistory),
	"places.sqlite": bit(markPlaces), "sessionstore.jsonlz4": bit(markSession), "global-messages-db.sqlite": bit(markMail),
	"player.log": bit(markUnity), "player-prev.log": bit(markUnity), "unityplayer.dll": bit(markUnity),
}

var modelExts = map[string]bool{".pth": true, ".gguf": true, ".safetensors": true, ".ggml": true, ".ckpt": true}

const bigModel = 20 << 20 // smaller ones ship inside all sorts of apps

// note records one file. parts is its path inside the folder, in lowercase.
func (s *insides) note(parts []string, base, ext string, size int64) {
	s.all.files++
	s.all.bytes += size
	dirs := parts[:len(parts)-1]
	m := extMarks[ext] | baseMarks[base]
	if strings.HasPrefix(base, "output_log") {
		m |= bit(markUnity)
	}
	for i, p := range dirs {
		if d := dirMarks[p]; d != 0 {
			m |= d
			continue
		}
		if i > 2 || len(p) < 4 {
			continue
		}
		switch p[0] {
		case 'a', 'w', 's', 'i', 'b', 'e':
			// uv names its cache folders by layout version: archive-v0, wheels-v5.
			if j := strings.LastIndex(p, "-v"); j > 0 && uvBuckets[p[:j]] {
				m |= bit(markUVCache) | bit(markPyCache)
			}
		case 'm':
			if strings.HasPrefix(p, "models--") { // Hugging Face
				m |= bit(markModel)
			}
		case 'p', 'c':
			if i < 2 && (strings.HasPrefix(p, "python3") || strings.HasPrefix(p, "cpython-")) {
				m |= bit(markPyInstall)
				if len(dirs) == i+1 && base == "python.exe" {
					m |= bit(markPyExe)
				}
			}
		}
	}
	if modelExts[ext] && size >= bigModel {
		m |= bit(markModel)
	}
	if n := len(dirs); n == 0 {
		s.rootExe = s.rootExe || ext == ".exe"
	} else {
		last := dirs[n-1]
		switch {
		case dirs[0] == "node_modules":
			m |= bit(markNodeGlobal)
		case len(dirs[0]) == 2 && n == 1 && len(base) == 66 && (strings.HasSuffix(base, "-a") || strings.HasSuffix(base, "-d")):
			m |= bit(markGoBuild)
		}
		if n > 2 && last != "" && len(dirs[1]) <= 4 && dirs[1][0] == 'v' && (dirs[0] == "store" || dirs[0] == "pnpm-store") && dirs[2] == "files" {
			m |= bit(markNodeCache) // pnpm
		}
		if base == "node.exe" && isVersion(last) || base == "node.exe" && n > 1 && isVersion(dirs[n-2]) {
			m |= bit(markNodeOwn)
		}
		if base == "javac.exe" && last == "bin" && (n == 1 || n == 2 && (strings.HasPrefix(dirs[0], "jdk") || strings.HasPrefix(dirs[0], "java"))) {
			m |= bit(markJDK)
		}
		if strings.HasPrefix(base, "sha256-") && last == "blobs" && n > 1 && (dirs[n-2] == "models" || n > 2 && dirs[n-3] == "models") {
			m |= bit(markModel) // Ollama
		}
		if n > 2 && dirs[0] == "saved" && dirs[1] == "config" && (dirs[2] == "windows" || dirs[2] == "windowsnoeditor" || dirs[2] == "windowsclient") {
			m |= bit(markUnreal)
		}
		if m&bit(markGameSave) != 0 && !(dirs[0] == "saved" || n > 1 && dirs[1] == "saved") {
			m &^= bit(markGameSave)
		}
	}
	if ext == ".vhdx" {
		if strings.Contains(strings.Join(parts, "/"), "docker") {
			m |= bit(markDocker)
		} else if base == "ext4.vhdx" {
			m |= bit(markDisk)
		}
	}
	for i := 0; m != 0; i, m = i+1, m>>1 {
		if m&1 != 0 {
			s.marks[i].files++
			s.marks[i].bytes += size
		}
	}
}

var uvBuckets = map[string]bool{"archive": true, "wheels": true, "simple": true, "sdists": true, "interpreter": true,
	"builds": true, "environments": true, "built-wheels": true}

// isVersion spots folders like v20.11.0.
func isVersion(s string) bool {
	s = strings.TrimPrefix(s, "v")
	return strings.Count(s, ".") == 2 && strings.Trim(s, "0123456789.") == ""
}

func (s *insides) has(m int) bool { return s.marks[m].files > 0 }

// mostly reports whether at least part (of 100) of the folder's bytes carry one of the marks.
func (s *insides) mostly(part int64, marks ...int) bool {
	var n int64
	for _, m := range marks {
		n += s.marks[m].bytes
	}
	return s.all.bytes > 0 && n*100 >= s.all.bytes*part
}

func (s *insides) filesMostly(part, m int) bool {
	return s.all.files > 0 && s.marks[m].files*100 >= s.all.files*part
}

// Folders that keep whole browsers or browser profiles for testing.
var testBrowsers = []string{"playwright", "puppeteer", "selenium", "cypress", "chromedriver"}

func (s *insides) clues(f *Folder) []kindClue {
	var out []kindClue
	sure := func(kind string) { out = append(out, kindClue{kind: kind, strong: true, from: fromInside}) }
	// A hint says how something was built. Apps of every kind are written in Python or
	// made with Unity, so it can't outvote what the app is known to be.
	hint := func(kind string) {
		out = append(out, kindClue{kind: kind, votes: 1, backs: true, from: fromInside})
	}
	name := norm(f.Name)

	// Package managers and languages. A cache is only a clue when it's most of the
	// folder: plenty of apps carry their own Python or Node.js files.
	switch {
	case s.has(markModel) && s.mostly(50, markModel):
		sure(kindModels)
	case s.mostly(50, markPyCache) || s.has(markUVCache) && name == "uv":
		sure(kindPython)
	case s.mostly(60, markPyInstall) && (s.has(markPyExe) || name == "python"), f.exeNames["python.exe"] && strings.HasPrefix(name, "python3"):
		sure(kindPython)
	case s.mostly(50, markPyPackage):
		hint(kindPython)
	}
	switch {
	case s.mostly(50, markNodeCache) || s.mostly(50, markNpmList) || s.mostly(30, markNodeOwn):
		sure(kindNode)
	case s.mostly(60, markNodeGlobal) && !s.has(markChromium) && !s.rootExe:
		hint(kindNode)
	}
	if s.mostly(50, markNuGet) {
		sure(kindDotNet)
	}
	if s.has(markJDK) || s.mostly(40, markMaven) || s.has(markMaven) && s.filesMostly(40, markMaven) {
		sure(kindJava)
	}
	if s.mostly(40, markCrate) {
		sure(kindRust)
	}
	if s.filesMostly(80, markGoBuild) {
		sure(kindGo)
	}

	// Disks for Docker and Linux.
	if s.mostly(50, markDocker) || s.mostly(50, markDisk) && strings.Contains(name, "docker") {
		sure(kindDocker)
	} else if s.mostly(50, markDisk) {
		sure(kindWSL)
	}

	// Editors.
	if s.has(markEditor) {
		sure(kindEditor)
	} else if s.has(markJetBrains) && strings.EqualFold(parentName(f), "JetBrains") {
		sure(kindDev)
	}

	// Browsers and mail. Electron apps and apps with a browser window inside them have
	// most of a browser's files, so only the ones a person's own browser has count.
	testing := false
	for _, w := range testBrowsers {
		testing = testing || strings.Contains(name, w)
	}
	switch {
	case s.has(markMail) && (s.has(markPlaces) || s.mostly(50, markMail)):
		sure(kindEmail)
	case s.has(markPlaces) && s.has(markSession), s.has(markBookmarks) && s.has(markHistory) && !s.has(markWebView):
		if !testing {
			sure(kindBrowser)
		}
	}

	// Games. An engine's files say how something was built, not that it's a game, so they
	// need saves or a second clue. Epic's launcher is built with Unreal too.
	if !launcherName(f) {
		switch {
		case s.has(markUEEditor):
		case s.has(markUnreal) && s.has(markGameSave):
			sure(kindUnreal)
		case s.has(markUnreal), f.GameShaped && s.has(markGameSave):
			hint(kindUnreal)
		case s.has(markUnity) && f.Saves:
			sure(kindUnity)
		case s.has(markUnity) && (strings.EqualFold(f.Root, "LocalLow") || f.Program):
			hint(kindUnity)
		case s.has(markRegion):
			sure(kindGame)
		case f.SaveFiles:
			hint(kindGame)
		}
	}

	if s.marks[markTorrent].files >= 3 && s.filesMostly(30, markTorrent) {
		sure(kindDownloads)
	}
	if shaderFolders[name] || s.all.bytes > 1<<20 && s.mostly(80, markShader) {
		sure(kindShaders)
	}
	return out
}

var shaderFolders = map[string]bool{"dxcache": true, "glcache": true, "dxccache": true, "vkcache": true, "oglcache": true,
	"shadercache": true, "d3dscache": true, "dx9cache": true}

// launcherName is true for names that say a folder belongs to a launcher or store.
func launcherName(f *Folder) bool {
	for _, w := range append(tokens(f.Name), tokens(f.Owner)...) {
		switch w {
		case "launcher", "launchers", "store", "hub":
			return true
		}
	}
	return false
}

// ---- Game libraries on this PC ----

var gameOnlySources = map[string]bool{sourceGOG: true, sourceUbisoft: true, sourceEA: true, sourceRiot: true, sourceBattleNet: true, sourceXbox: true}

// libraryClue uses what Steam and other launchers on this PC say they installed.
func libraryClue(f *Folder, inv *Inventory) []kindClue {
	if inv == nil || !f.Identified || launcherName(f) {
		return nil
	}
	sure := []kindClue{{kind: kindGame, strong: true, from: fromLibrary}}
	source := ""
	if ownApp(f) {
		source = f.app.Source
	}
	named := hasEvidence(f, steamEvidence)
	if source == sourceSteam || named {
		// Steam also sells programs like Wallpaper Engine, and says which is which.
		switch inv.Steam.kindOf(f.Owner) {
		case "game", "demo":
			return sure
		case "":
			return []kindClue{{kind: kindGame, votes: 1, from: fromLibrary}}
		}
		return nil
	}
	if gameOnlySources[source] {
		return sure
	}
	if source == sourceEpic { // Epic has a few ordinary apps too
		return []kindClue{{kind: kindGame, votes: 1, from: fromLibrary}}
	}
	return nil
}

// ownApp is true when the program matched to a folder is the one its card names, not
// just another program from the same company.
func ownApp(f *Folder) bool {
	if f.app == nil {
		return false
	}
	app, owner := norm(cleanName(f.app.Name)), norm(f.Owner)
	if app == owner {
		return true
	}
	// Vortex Mod Manager is the Vortex that's installed. Logitech isn't Logitech Capture:
	// a folder named after the company can hold any of its programs.
	return len(app) >= 5 && len(owner) >= 5 && (strings.HasPrefix(app, owner) || strings.HasPrefix(owner, app)) &&
		companyKey(f.Owner) != companyKey(f.app.Publisher)
}

// ---- Clue 3: what programs say about themselves ----

// programDetails reads the name, company and description stored in the main program of an
// install folder. It's set per platform.
var programDetails = func(dir string) string { return "" }

var (
	detailsMu   sync.Mutex
	detailsSeen = map[string]string{}
)

func programClue(f *Folder) []kindClue {
	about := f.About
	if !sharesWord(append(tokens(f.Owner), tokens(f.Name)...), tokens(about)) {
		about = "" // a helper program from someone else
	}
	if about == "" && f.Identified && ownApp(f) && !f.app.Broken {
		for _, p := range f.app.Paths {
			if p == "" || samePathOrInside(p, f.Path) {
				continue
			}
			key := strings.ToLower(filepath.Clean(p))
			detailsMu.Lock()
			got, ok := detailsSeen[key]
			if !ok {
				got = programDetails(p)
				detailsSeen[key] = got
			}
			detailsMu.Unlock()
			about = got
			break
		}
	}
	if k := kindFromText(about); k != "" {
		return []kindClue{{kind: k, votes: 1, from: fromProgram}}
	}
	return nil
}

// ---- After the kind is known ----

// uvCacheHelp is for uv's cache. uv's own guide says never to change it by hand.
const uvCacheHelp = "Keep the folder, and don't delete files in it by hand. To free up space, open Terminal and run: uv cache clean"

// finishKind tags a folder and settles the wording that depends on what sort of app it
// is. The label, how sure it is, and what can be removed are all decided before this.
func finishKind(f *Folder, inv *Inventory) {
	usual := !f.Program && f.Advice == advice(f)
	setKind(f, inv)
	if b := f.buried; b != nil && !f.Saves {
		// Saves inside a cache folder. A code package's test files look the same, so
		// they need to be in a game, or in something that could be one and might go.
		if family(f.Kind) == kindGame || b.sure && f.Verdict != VerdictInUse && family(f.Kind) != kindDev {
			f.Saves, f.SaveFiles, f.SaveHint = true, b.sure, b.hint
			f.Evidence = append(f.Evidence, "Possible save data: "+f.SaveHint)
		}
	}
	if usual {
		f.Advice = advice(f)
	}
	if f.inside.has(markUVCache) && norm(f.Name) == "uv" {
		if f.Owner == "Uv" {
			f.Owner = "uv"
			f.Why = strings.ReplaceAll(f.Why, "Uv ", "uv ")
		}
		f.Why += " uv installs Python and Python packages, and this is where it keeps its downloads."
		if f.Verdict == VerdictInUse {
			f.Advice = uvCacheHelp
		}
	}
	if f.Kind != "" {
		f.Evidence = append(f.Evidence, "Tagged "+f.Kind+" from "+f.KindFrom)
	}
}
