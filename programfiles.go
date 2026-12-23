package main

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync/atomic"
	"time"
)

// ---- Program Files ----
//
// The Program Files tab reads the same way as the AppData one, but asks a different
// question: is anything installed still pointing at this folder? Then each Program Files
// folder is matched with the AppData folders of the same program, so either side can
// confirm or question the other.

// Folders that come with Windows or are shared by many programs.
var windowsProgramFolders = map[string]bool{
	"commonfiles": true, "windowsapps": true, "modifiablewindowsapps": true, "internetexplorer": true,
	"windowsdefender": true, "windowsdefenderadvancedthreatprotection": true, "windowsmail": true,
	"windowsmediaplayer": true, "windowsnt": true, "windowsphotoviewer": true, "windowsportabledevices": true,
	"windowssecurity": true, "windowssidebar": true, "windowspowershell": true, "windowsmultimediaplatform": true,
	"windowsjournal": true, "windowskits": true, "referenceassemblies": true, "msbuild": true, "dotnet": true,
	"microsoftnet": true, "uninstallinformation": true, "microsoftupdatehealthtools": true, "microsoftsdks": true,
	"installshieldinstallationinformation": true, "packagecache": true, "dotnetcore": true,
}

// Sources that prove a program is set up to run from a folder.
var strongSources = map[string]bool{sourceService: true, sourceInstalled: true, sourceSteam: true, sourceEpic: true, sourceGOG: true, sourceStore: true,
	sourceUbisoft: true, sourceEA: true, sourceRiot: true, sourceBattleNet: true, sourceXbox: true}

func isWindowsProgramFolder(f *Folder) bool {
	n := norm(f.Name)
	if windowsProgramFolders[n] || strings.HasPrefix(strings.ToLower(f.Name), "windows ") {
		return true
	}
	return norm(parentName(f)) == "commonfiles"
}

// appsPointingAt lists what's known to run from inside a folder, best evidence first.
func appsPointingAt(f *Folder, inv *Inventory) []*App {
	var out []*App
	for i := range inv.Apps {
		a := &inv.Apps[i]
		if a.Source == sourceProgFiles || a.Source == sourceDisk || a.Broken {
			continue
		}
		for _, p := range a.Paths {
			if samePathOrInside(p, f.Path) {
				out = append(out, a)
				break
			}
		}
	}
	rank := func(a *App) int {
		switch {
		case strongSources[a.Source]:
			return 0
		case a.Source == sourceStartup || a.Source == sourceShortcut || a.Source == sourceStart:
			return 1
		}
		return 2
	}
	sort.SliceStable(out, func(i, j int) bool { return rank(out[i]) < rank(out[j]) })
	return out
}

// installedByName finds an installed program with this folder's name, wherever it is.
func installedByName(f *Folder, inv *Inventory) *App {
	want := norm(f.Name)
	if len(want) < 2 {
		return nil
	}
	for i := range inv.Apps {
		a := &inv.Apps[i]
		if !strongSources[a.Source] || a.Broken {
			continue
		}
		if n := norm(cleanName(a.Name)); (len(want) >= 4 && (n == want || n == norm(cleanName(f.Name)) || norm(a.Name) == want)) || (len(want) >= 5 && strings.HasPrefix(n, want)) || isInitials(f.Name, a.Name) {
			return a
		}
	}
	return nil
}

// ClassifyProgram labels a folder in Program Files.
func ClassifyProgram(f *Folder, inv *Inventory, now time.Time) {
	f.Program = true
	defer tidyOwner(f)
	defer notLeftoverIfBlind(f)
	evidence := func(s string) { f.Evidence = append(f.Evidence, s) }
	days := int(now.Sub(f.Newest).Hours() / 24)
	stale := !f.Newest.IsZero() && now.Sub(f.Newest) >= leftoverAge
	empty := f.Files == 0 && f.Unreadable == 0 && f.Links == 0
	age := FormatAge(f.Newest, now)
	changed := tr("program.changed", age)
	if f.Newest.IsZero() {
		changed = ""
	}
	name := func() (string, bool) {
		if p := usableProduct(f); p != "" {
			return p, true
		}
		if e := lookupKB(f); e != nil && !e.Shared && !e.Group {
			f.ownerFromList = true
			return e.Owner, true
		}
		return readableName(f.Name), false
	}
	uninstallAdvice := tr("program.uninstall")

	if f.Loose || isWindowsProgramFolder(f) {
		f.Owner, f.Identified = "Windows", true
		if norm(f.Name) == "commonfiles" || norm(parentName(f)) == "commonfiles" {
			f.Owner = "Shared program files"
		}
		f.Verdict, f.Confidence = VerdictWindows, "High"
		f.Why = tr("program.shared")
		f.Advice = tr("program.leave")
		evidence(tr("program.standard"))
		return
	}
	if empty {
		f.Owner, f.Guessed = readableName(f.Name), true
		f.Verdict, f.Confidence = VerdictEmpty, "High"
		f.Why = tr("program.empty")
		f.Advice = tr("program.emptyAdmin")
		evidence(tr("evidence.empty"))
		return
	}
	if apps := appsPointingAt(f, inv); len(apps) > 0 {
		a := apps[0]
		f.app = a
		f.Owner, f.Identified = cleanName(a.Name), true
		f.Verdict = VerdictInUse
		switch {
		case a.Source == sourceService:
			f.Confidence = "High"
			f.Why = tr("program.service", f.ownerText())
			f.Advice = tr("program.serviceKeep")
		case strongSources[a.Source]:
			f.Confidence = "High"
			f.Why = tr("program.here", f.ownerText())
			f.Advice = uninstallAdvice
		case a.Source == sourceRan:
			f.Confidence = "Medium"
			f.Why = tr("program.ran", f.ownerText())
			f.Advice = tr("program.manual")
		default:
			f.Confidence = "High"
			f.Why = tr("program.startup", f.ownerText())
			f.Advice = uninstallAdvice
		}
		evidence(tr("evidence.source", sourceText(a.Source)))
		return
	}
	if proc, running := runningMatch(f, inv); running {
		f.Owner, f.Identified = cleanName(strings.TrimSuffix(proc.Name, ".exe")), true
		if n, ok := name(); ok {
			f.Owner = n
		}
		f.Verdict, f.Confidence = VerdictInUse, "High"
		f.Why = tr("program.running", f.ownerText())
		f.Advice = uninstallAdvice
		evidence(tr("evidence.running", proc.Name))
		return
	}
	if hasDriverFiles(f.Path, 3) {
		f.Owner, f.Identified = readableName(f.Name), true
		if n, ok := name(); ok {
			f.Owner = n
		}
		f.Verdict, f.Confidence = VerdictWindows, "Medium"
		f.Why = tr("program.driver")
		f.Advice = tr("program.keepDriver")
		evidence(tr("program.driverFiles"))
		return
	}
	// Updaters and helpers count too: GoogleUpdater's only program is updater.exe.
	hasProgram := f.ProgBytes > 0 || len(f.Exes) > 0
	recent := !f.Newest.IsZero() && now.Sub(f.Newest) < 30*24*time.Hour
	veryOld := !f.Newest.IsZero() && now.Sub(f.Newest) >= 365*24*time.Hour
	if a := installedByName(f, inv); a != nil {
		f.app = a
		f.Owner, f.Identified = cleanName(a.Name), true
		elsewhere := ""
		for _, p := range a.Paths {
			if exists(p) {
				elsewhere = p
				break
			}
		}
		switch {
		case elsewhere == "":
			f.Verdict, f.Confidence = VerdictInUse, "Medium"
			f.Why = tr("program.sameName", f.ownerText())
			f.Advice = uninstallAdvice
		case hasProgram:
			f.Verdict, f.Confidence = VerdictUnsure, "Medium"
			f.Why = tr("program.otherCopy", f.ownerText(), elsewhere, changed)
			f.Advice = tr("program.check")
		default:
			f.Verdict, f.Confidence = VerdictLeftover, "Medium"
			f.Why = tr("program.old", f.ownerText(), elsewhere, changed)
			f.Advice = tr("program.backup")
		}
		evidence(tr("evidence.source", sourceText(a.Source)))
		return
	}
	owner, known := name()
	f.Owner, f.Identified, f.Guessed = owner, known, !known
	if known {
		evidence(tr("program.named"))
	} else {
		evidence(tr("program.guess"))
	}
	evidence(tr("program.unlisted"))
	switch {
	case recent:
		f.Verdict, f.Confidence = VerdictUnsure, "Medium"
		f.Why = tr("program.recent", age)
		f.Advice = tr("advice.unsure")
	case !hasProgram:
		f.Verdict, f.Confidence = VerdictLeftover, "Medium"
		if stale {
			f.Confidence = "High"
		}
		f.Why = tr("program.leftover", changed)
		f.Advice = tr("program.backupSettings")
	case veryOld:
		f.Verdict, f.Confidence = VerdictLeftover, "Medium"
		f.Why = tr("program.noLinks", changed)
		f.Advice = tr("program.manualCheck")
	default:
		f.Verdict, f.Confidence = VerdictUnsure, "Medium"
		f.Why = tr("program.unsure", changed)
		f.Advice = tr("advice.unsure")
	}
	_, _ = days, stale
}

func hasDriverFiles(dir string, depth int) bool {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return false
	}
	for _, e := range entries {
		ext := strings.ToLower(filepath.Ext(e.Name()))
		if !e.IsDir() && (ext == ".sys" || ext == ".inf") {
			return true
		}
	}
	if depth > 0 {
		for _, e := range entries {
			if e.IsDir() && hasDriverFiles(filepath.Join(dir, e.Name()), depth-1) {
				return true
			}
		}
	}
	return false
}

// ScanProgramFiles reads Program Files the same way as AppData.
func ScanProgramFiles(roots []Root, inv *Inventory, stop *atomic.Bool, report func(Progress), product func(*Folder)) []*Folder {
	return scanWith(listTargets(roots), ClassifyProgram, inv, stop, report, product)
}

// Owners too broad to tie two folders together.
var vagueOwners = map[string]bool{"windows": true, "microsoft": true, "unknown": true, "nvidiagraphicsdriver": true,
	"temporaryfiles": true, "windowsandapps": true, "sharedprogramfiles": true, "amicrosoftstoreapp": true}

// CrossReference pairs Program Files folders with the AppData folders of the same
// program, then lets each side check the other.
func CrossReference(appData, progs []*Folder, now time.Time) {
	for _, a := range appData {
		a.Related = nil
	}
	for _, p := range progs {
		p.Related = nil
	}
	linked := func(a, p *Folder) bool {
		if a.Verdict == VerdictWindows || p.Verdict == VerdictWindows {
			return false
		}
		if a.app != nil {
			for _, path := range a.app.Paths {
				if samePathOrInside(path, p.Path) {
					return true
				}
			}
			if p.app == a.app {
				return true
			}
		}
		if a.RanFrom != "" && samePathOrInside(a.RanFrom, p.Path) {
			return true
		}
		an, pn := norm(a.Owner), norm(p.Owner)
		if len(an) >= 4 && an == pn && !vagueOwners[an] {
			return true
		}
		// A guessed name on the Program Files side is still the folder's own name.
		return len(an) >= 5 && an == norm(p.Name) && !vagueOwners[an]
	}
	for _, p := range progs {
		for _, a := range appData {
			if linked(a, p) {
				p.Related = append(p.Related, a)
				a.Related = append(a.Related, p)
			}
		}
	}
	recent := func(f *Folder) bool { return !f.Newest.IsZero() && now.Sub(f.Newest) <= 30*24*time.Hour }
	for _, p := range progs {
		if p.Verdict != VerdictLeftover && p.Verdict != VerdictUnsure {
			continue
		}
		// Data being written lately is a sign the program still runs.
		for _, a := range p.Related {
			if recent(a) && len(p.Exes) > 0 {
				p.Verdict, p.Confidence = VerdictInUse, "Medium"
				p.Why = tr("program.linked", a.Rel, FormatAge(a.Newest, now))
				p.Advice = tr("program.keep")
				p.Evidence = append(p.Evidence, tr("related.recent"))
				break
			}
		}
	}
	for _, a := range appData {
		if a.Verdict != VerdictInUse || a.app == nil || (a.app.Source != sourceProgFiles && a.app.Source != sourceDisk) {
			continue
		}
		// It was only called in use because its program folder exists. If that folder
		// looks left behind itself, so might this.
		for _, p := range a.Related {
			if p.Verdict == VerdictLeftover && !recent(a) {
				a.Verdict, a.Confidence = VerdictUnsure, "Medium"
				a.Why = tr("related.reason", p.Path, FormatAge(a.Newest, now))
				a.Evidence = append(a.Evidence, tr("related.old"))
				break
			}
		}
	}
}

// RelatedText describes the matching folders for the details panel and the report.
func RelatedText(f *Folder, now time.Time) string { return current.related(f) }

func (l *catalog) related(f *Folder) string {
	if len(f.Related) == 0 {
		return ""
	}
	var parts []string
	for i, r := range f.Related {
		if i == 4 {
			parts = append(parts, l.text("related.more", len(f.Related)-4))
			break
		}
		where := r.Rel
		if r.Program {
			where = r.Path
		}
		parts = append(parts, l.text("related.item", where, FormatSize(r.Size), strings.ToLower(l.text(r.Verdict.key()))))
	}
	items := strings.Join(parts, l.text("list.semicolon"))
	if f.Program {
		return l.text("related.app", items)
	}
	return l.plural("related.program", len(f.Related), items)
}
