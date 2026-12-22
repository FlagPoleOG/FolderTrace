//go:build windows

package main

import (
	"fmt"
	"os"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"
)

const windowClassName = "FolderTraceMainWindow"

var (
	user32   = systemDLL("user32.dll")
	shell32  = systemDLL("shell32.dll")
	gdi32    = systemDLL("gdi32.dll")
	comctl32 = systemDLL("comctl32.dll")
	comdlg32 = systemDLL("comdlg32.dll")
	uxtheme  = systemDLL("uxtheme.dll")
	dwmapi   = systemDLL("dwmapi.dll")

	procRegisterClassExW       = user32.NewProc("RegisterClassExW")
	procCreateWindowExW        = user32.NewProc("CreateWindowExW")
	procDefWindowProcW         = user32.NewProc("DefWindowProcW")
	procCallWindowProcW        = user32.NewProc("CallWindowProcW")
	procSetWindowLongPtrW      = user32.NewProc("SetWindowLongPtrW")
	procGetMessageW            = user32.NewProc("GetMessageW")
	procTranslateMessage       = user32.NewProc("TranslateMessage")
	procDispatchMessageW       = user32.NewProc("DispatchMessageW")
	procIsDialogMessageW       = user32.NewProc("IsDialogMessageW")
	procPostMessageW           = user32.NewProc("PostMessageW")
	procSendMessageW           = user32.NewProc("SendMessageW")
	procPostQuitMessage        = user32.NewProc("PostQuitMessage")
	procShowWindow             = user32.NewProc("ShowWindow")
	procSetWindowPos           = user32.NewProc("SetWindowPos")
	procGetClientRect          = user32.NewProc("GetClientRect")
	procInvalidateRect         = user32.NewProc("InvalidateRect")
	procUpdateWindow           = user32.NewProc("UpdateWindow")
	procRedrawWindow           = user32.NewProc("RedrawWindow")
	procBeginPaint             = user32.NewProc("BeginPaint")
	procEndPaint               = user32.NewProc("EndPaint")
	procFillRect               = user32.NewProc("FillRect")
	procDrawTextW              = user32.NewProc("DrawTextW")
	procGetDpiForWindow        = user32.NewProc("GetDpiForWindow")
	procGetDpiForSystem        = user32.NewProc("GetDpiForSystem")
	procLoadCursorW            = user32.NewProc("LoadCursorW")
	procTrackMouseEvent        = user32.NewProc("TrackMouseEvent")
	procGetWindowTextW         = user32.NewProc("GetWindowTextW")
	procGetWindowTextLengthW   = user32.NewProc("GetWindowTextLengthW")
	procSetWindowTextW         = user32.NewProc("SetWindowTextW")
	procSetFocus               = user32.NewProc("SetFocus")
	procMessageBoxW            = user32.NewProc("MessageBoxW")
	procOpenClipboard          = user32.NewProc("OpenClipboard")
	procCloseClipboard         = user32.NewProc("CloseClipboard")
	procEmptyClipboard         = user32.NewProc("EmptyClipboard")
	procSetClipboardData       = user32.NewProc("SetClipboardData")
	procExtractIconExW         = shell32.NewProc("ExtractIconExW")
	procShellExecuteW          = shell32.NewProc("ShellExecuteW")
	procCreateCompatibleDC     = gdi32.NewProc("CreateCompatibleDC")
	procCreateCompatibleBitmap = gdi32.NewProc("CreateCompatibleBitmap")
	procSelectObject           = gdi32.NewProc("SelectObject")
	procDeleteObject           = gdi32.NewProc("DeleteObject")
	procDeleteDC               = gdi32.NewProc("DeleteDC")
	procBitBlt                 = gdi32.NewProc("BitBlt")
	procCreateSolidBrush       = gdi32.NewProc("CreateSolidBrush")
	procSetTextColor           = gdi32.NewProc("SetTextColor")
	procSetBkColor             = gdi32.NewProc("SetBkColor")
	procSetBkMode              = gdi32.NewProc("SetBkMode")
	procCreateFontW            = gdi32.NewProc("CreateFontW")
	procInitCommonControlsEx   = comctl32.NewProc("InitCommonControlsEx")
	procGetSaveFileNameW       = comdlg32.NewProc("GetSaveFileNameW")
	procSetWindowTheme         = uxtheme.NewProc("SetWindowTheme")
	procDwmSetWindowAttribute  = dwmapi.NewProc("DwmSetWindowAttribute")
	procGlobalAlloc            = kernel32.NewProc("GlobalAlloc")
	procGlobalLock             = kernel32.NewProc("GlobalLock")
	procGlobalUnlock           = kernel32.NewProc("GlobalUnlock")
	procGlobalFree             = kernel32.NewProc("GlobalFree")
	procGetModuleHandleW       = kernel32.NewProc("GetModuleHandleW")
	procCreatePopupMenu        = user32.NewProc("CreatePopupMenu")
	procAppendMenuW            = user32.NewProc("AppendMenuW")
	procTrackPopupMenu         = user32.NewProc("TrackPopupMenu")
	procDestroyMenu            = user32.NewProc("DestroyMenu")
	procGetWindowRect          = user32.NewProc("GetWindowRect")
	procGetWindowLongPtrW      = user32.NewProc("GetWindowLongPtrW")
	procSystemParametersInfoW  = user32.NewProc("SystemParametersInfoW")
	procGetSysColor            = user32.NewProc("GetSysColor")
	procScreenToClient         = user32.NewProc("ScreenToClient")
	procSetTimer               = user32.NewProc("SetTimer")
	procKillTimer              = user32.NewProc("KillTimer")
	procGetFocus               = user32.NewProc("GetFocus")
	procImageListCreate        = comctl32.NewProc("ImageList_Create")
	procImageListDestroy       = comctl32.NewProc("ImageList_Destroy")
)

const (
	wmDestroy       = 0x0002
	wmSize          = 0x0005
	wmPaint         = 0x000F
	wmClose         = 0x0010
	wmEraseBkgnd    = 0x0014
	wmSettingChange = 0x001A
	wmGetMinMaxInfo = 0x0024
	wmSetFont       = 0x0030
	wmDrawItem      = 0x002B
	wmNotify        = 0x004E
	wmCommand       = 0x0111
	wmCtlColorEdit  = 0x0133
	wmTimer         = 0x0113
	wmMouseMove     = 0x0200
	wmLButtonDown   = 0x0201
	wmLButtonDbl    = 0x0203
	wmMouseLeave    = 0x02A3
	wmMouseWheel    = 0x020A
	wmDpiChanged    = 0x02E0
	wmApp           = 0x8000
	wmScanProgress  = wmApp + 1
	wmScanDone      = wmApp + 2

	wsChild, wsVisible, wsTabStop = 0x40000000, 0x10000000, 0x00010000
	wsBorder, wsClipChildren      = 0x00800000, 0x02000000
	wsOverlappedWindow            = 0x00CF0000
	wsExControlParent             = 0x00010000
	cwUseDefault                  = 0x80000000
	bsOwnerDraw                   = 0xB
	esAutoHScroll                 = 0x80
	swHide, swShow                = 0, 5
	emSetCueBanner                = 0x1501
	enChange                      = 0x0300
	enSetFocus, enKillFocus       = 0x0100, 0x0200

	dtLeft, dtCenter, dtRight = 0, 1, 2
	dtVCenter, dtSingleLine   = 4, 0x20
	dtWordBreak, dtCalcRect   = 0x10, 0x400
	dtNoPrefix, dtEndEllipsis = 0x800, 0x8000
	dtPathEllipsis            = 0x4000
	dtEditControl             = 0x2000

	odsSelected, odsFocus = 0x1, 0x10
	odsNoFocusRect        = 0x200
	tmeLeave              = 0x2
	gwlpWndProc           = ^uintptr(3) // -4

	lvsReport, lvsSingleSel, lvsShowSel, lvsOwnerData = 0x1, 0x4, 0x8, 0x1000
	lvmSetBkColor                                     = 0x1001
	lvmGetNextItem                                    = 0x100C
	lvmEnsureVisible                                  = 0x1013
	lvmRedrawItems                                    = 0x1015
	lvmSetColumnWidth                                 = 0x101E
	lvmGetHeader                                      = 0x101F
	lvmSetTextColor                                   = 0x1024
	lvmSetTextBkColor                                 = 0x1026
	lvmSetItemState                                   = 0x102B
	lvmSetItemCount                                   = 0x102F
	lvmSetExtStyle                                    = 0x1036
	lvmInsertColumnW                                  = 0x1061

	nmDblClk, nmReturn, nmCustomDraw = 0xFFFFFFFD, 0xFFFFFFFC, 0xFFFFFFF4
	nmClick, lvnKeyDown              = 0xFFFFFFFE, 0xFFFFFF65
	lvnItemChanged, lvnColumnClick   = 0xFFFFFF9B, 0xFFFFFF94
	lvnGetDispInfoW                  = 0xFFFFFF4F
)

const (
	kindTab       = iota // AppData and Program Files, on the color field
	kindField            // an outlined button on the color field
	kindFilter           // a pill that also explains the marks on the map
	kindPrimary          // the one thing to do next
	kindSecondary        // outlined in the accent
	kindToggle           // outlined in the accent, solid when it's on
	kindMark             // Right and Wrong: quiet until picked
)

const (
	idAll = 100 + iota
	idLeftover
	idUnsure
	idInUse
	idWindows
	idEmpty
	idSaves
	idRescan
	idSave
	idStop
	idSearchDrives
	idOpen
	idCopy
	idRight
	idWrong
	idSearch
	idNote
	idList
	idTabApp
	idTabProg
	idMore
	idDelete
	idFeedback
	idRate
	idUseThis
	idMoreApps
	idLookup
	idThemeAuto
	idThemeLight
	idThemeDark
	idThemeDim
	idSortFolder
)

type winRect struct{ l, t, r, b int32 }

func (r winRect) w() int32 { return r.r - r.l }
func (r winRect) h() int32 { return r.b - r.t }

type point struct{ x, y int32 }

type paintStruct struct {
	hdc      uintptr
	fErase   int32
	rc       winRect
	fRest    int32
	fUpdate  int32
	reserved [32]byte
}

type wndClassEx struct {
	cbSize        uint32
	style         uint32
	lpfnWndProc   uintptr
	cbClsExtra    int32
	cbWndExtra    int32
	hInstance     uintptr
	hIcon         uintptr
	hCursor       uintptr
	hbrBackground uintptr
	lpszMenuName  *uint16
	lpszClassName *uint16
	hIconSm       uintptr
}

type winMsg struct {
	hwnd    uintptr
	message uint32
	wParam  uintptr
	lParam  uintptr
	time    uint32
	pt      point
	private uint32
}

type drawItemStruct struct {
	ctlType, ctlID, itemID, itemAction, itemState uint32
	hwndItem, hDC                                 uintptr
	rc                                            winRect
	itemData                                      uintptr
}

type lvColumn struct {
	mask             uint32
	fmt              int32
	cx               int32
	pszText          *uint16
	cchTextMax       int32
	iSubItem         int32
	iImage, iOrder   int32
	cxMin, cxDefault int32
	cxIdeal          int32
}

type lvItem struct {
	mask             uint32
	iItem, iSubItem  int32
	state, stateMask uint32
	pszText          *uint16
	cchTextMax       int32
	iImage           int32
	lParam           uintptr
	iIndent          int32
	iGroupId         int32
	cColumns         uint32
	puColumns        uintptr
	piColFmt         uintptr
	iGroup           int32
}

type openFileName struct {
	lStructSize       uint32
	hwndOwner         uintptr
	hInstance         uintptr
	lpstrFilter       *uint16
	lpstrCustomFilter *uint16
	nMaxCustFilter    uint32
	nFilterIndex      uint32
	lpstrFile         *uint16
	nMaxFile          uint32
	lpstrFileTitle    *uint16
	nMaxFileTitle     uint32
	lpstrInitialDir   *uint16
	lpstrTitle        *uint16
	Flags             uint32
	nFileOffset       uint16
	nFileExtension    uint16
	lpstrDefExt       *uint16
	lCustData         uintptr
	lpfnHook          uintptr
	lpTemplateName    *uint16
	pvReserved        uintptr
	dwReserved        uint32
	FlagsEx           uint32
}

type trackMouse struct {
	cbSize, dwFlags uint32
	hwnd            uintptr
	hover           uint32
}

type initCommon struct{ size, icc uint32 }

// These fail to compile if a Win32 structure doesn't have its documented 64-bit size.
const (
	_ = uint(80 - unsafe.Sizeof(wndClassEx{}))
	_ = uint(unsafe.Sizeof(wndClassEx{}) - 80)
	_ = uint(48 - unsafe.Sizeof(winMsg{}))
	_ = uint(unsafe.Sizeof(winMsg{}) - 48)
	_ = uint(64 - unsafe.Sizeof(drawItemStruct{}))
	_ = uint(unsafe.Sizeof(drawItemStruct{}) - 64)
	_ = uint(56 - unsafe.Sizeof(lvColumn{}))
	_ = uint(unsafe.Sizeof(lvColumn{}) - 56)
	_ = uint(88 - unsafe.Sizeof(lvItem{}))
	_ = uint(unsafe.Sizeof(lvItem{}) - 88)
	_ = uint(152 - unsafe.Sizeof(openFileName{}))
	_ = uint(unsafe.Sizeof(openFileName{}) - 152)
	_ = uint(72 - unsafe.Sizeof(paintStruct{}))
	_ = uint(unsafe.Sizeof(paintStruct{}) - 72)
)

func ptr(u uintptr) unsafe.Pointer { return *(*unsafe.Pointer)(unsafe.Pointer(&u)) }
func wstr(s string) *uint16 {
	p, err := syscall.UTF16PtrFromString(strings.ReplaceAll(s, "\x00", ""))
	if err != nil {
		p, _ = syscall.UTF16PtrFromString("")
	}
	return p
}

//go:uintptrescapes
func send(h uintptr, msg uint32, w, l uintptr) uintptr {
	r, _, _ := procSendMessageW.Call(h, uintptr(msg), w, l)
	return r
}

func colorRef(c uint32) uintptr { return uintptr((c>>16)&0xFF | c&0xFF00 | (c&0xFF)<<16) }

func systemUsesDark() bool {
	k, ok := openKey(syscall.HKEY_CURRENT_USER, `Software\Microsoft\Windows\CurrentVersion\Themes\Personalize`, 0)
	if !ok {
		return false
	}
	defer syscall.RegCloseKey(k)
	var v, size uint32 = 1, 4
	if syscall.RegQueryValueEx(k, wstr("AppsUseLightTheme"), nil, nil, (*byte)(unsafe.Pointer(&v)), &size) != nil {
		return false
	}
	return v == 0
}

type control struct {
	hwnd  uintptr
	id    int
	kind  int
	text  string
	count string // beside a filter's name
	on    bool
	hover bool
	orig  uintptr
}

var colTitles = []string{"", "Belongs to", "Size", "Last changed", "Status", "Folder"}

type winUI struct {
	hwnd, instance, list, header uintptr
	listOrig, headOrig           uintptr
	search, note                 uintptr
	dpi, width, height           int32
	theme                        palette
	c                            canvas
	measureDC, editBrush         uintptr
	fBody                        uintptr // for the edit boxes and what screen readers see
	rowImages                    uintptr // an empty picture that sets the row height
	controls                     map[int]*control
	byHwnd                       map[uintptr]*control

	// Places, in 100% pixels.
	w, h, fieldH, caseX, caseW, listW float64
	rowsY, rowsH, barY, barH          float64
	caseBtnY, caseMarkY, pillPad      float64
	searchBox, noteBox                [4]float64 // x, y, width, height
	cols                              [6]float64
	barText                           []string
	tiles                             []tile
	hoverTile                         int     // the block under the mouse, or -1
	caseScroll, caseMost              float64 // the folder card, when its text is long

	dataDir  string
	marks    Marks
	uses     UseMarks // folders the person said they use
	stats    Stats
	settings Settings
	all      []*Folder // the folders on the tab being shown
	allApp   []*Folder
	allProg  []*Folder
	checked  map[string]bool // paths the person picked to remove
	tab      int             // idTabApp or idTabProg
	view     []*Folder
	sum      Summary
	biggest  int64 // the biggest folder in view, for the size bars
	warns    []string
	selPath  string

	filter    int // an id from idAll to idWindows
	savesOnly bool
	sortCol   int
	sortAsc   bool
	loadingUI bool

	scanning     bool
	stop         *atomic.Bool
	progMu       sync.Mutex
	prog         Progress
	stage        string
	step         int // which of the three parts of a scan is running
	progPending  atomic.Bool
	scanResult   []*Folder
	scanInv      *Inventory
	scanProgs    []*Folder
	scanCanceled bool
	scanErr      string
	msg          string
	msgErr       bool
	now          time.Time
}

var theUI *winUI

func fatal(msg string) {
	_, _, _ = procMessageBoxW.Call(0, uintptr(unsafe.Pointer(wstr(msg))), uintptr(unsafe.Pointer(wstr("FolderTrace"))), 0x10)
	os.Exit(1)
}

func (u *winUI) S(v int32) int32 { return v * u.dpi / 96 }

func runUI() {
	runtime.LockOSThread()
	u := &winUI{checked: map[string]bool{}, controls: map[int]*control{}, byHwnd: map[uintptr]*control{}, filter: idLeftover, tab: idTabApp, sortCol: colSize, dpi: 96, hoverTile: -1, now: time.Now()}
	u.dataDir = DataDir()
	u.marks = LoadMarks(u.dataDir)
	u.uses = LoadUseMarks(u.dataDir)
	u.stats = LoadStats(u.dataDir)
	u.settings = LoadSettings(u.dataDir)
	theUI = u
	icc := initCommon{size: 8, icc: 0x1 | 0x4000}
	_, _, _ = procInitCommonControlsEx.Call(uintptr(unsafe.Pointer(&icc)))
	u.instance, _, _ = procGetModuleHandleW.Call(0)
	if procGetDpiForSystem.Find() == nil {
		if d, _, _ := procGetDpiForSystem.Call(); d != 0 {
			u.dpi = int32(d)
		}
	}
	startGDIPlus()
	loadFonts()
	u.loadTheme()
	var large, small uintptr
	if exe, err := os.Executable(); err == nil {
		_, _, _ = procExtractIconExW.Call(uintptr(unsafe.Pointer(wstr(exe))), 0,
			uintptr(unsafe.Pointer(&large)), uintptr(unsafe.Pointer(&small)), 1)
	}
	cursor, _, _ := procLoadCursorW.Call(0, 32512)
	wc := wndClassEx{style: 0x3, lpfnWndProc: syscall.NewCallback(windowProc), hInstance: u.instance,
		lpszClassName: wstr(windowClassName), hIcon: large, hIconSm: small, hCursor: cursor}
	wc.cbSize = uint32(unsafe.Sizeof(wc))
	if r, _, err := procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc))); r == 0 {
		fatal("FolderTrace couldn't create its window: " + err.Error())
	}
	cw := uintptr(cwUseDefault)
	hwnd, _, err := procCreateWindowExW.Call(wsExControlParent, uintptr(unsafe.Pointer(wstr(windowClassName))),
		uintptr(unsafe.Pointer(wstr("FolderTrace"))), wsOverlappedWindow|wsClipChildren,
		cw, cw, uintptr(u.S(1240)), uintptr(u.S(820)), 0, 0, u.instance, 0)
	if hwnd == 0 {
		fatal("FolderTrace couldn't create its window: " + err.Error())
	}
	u.hwnd = hwnd
	if procGetDpiForWindow.Find() == nil {
		if d, _, _ := procGetDpiForWindow.Call(hwnd); d != 0 {
			u.dpi = int32(d)
		}
	}
	u.applyTitleBar()
	u.createControls()
	u.makeFonts()
	u.applyListTheme()
	u.layout()
	_, _, _ = procShowWindow.Call(hwnd, swShow)
	demoStart(hwnd)
	u.startScan(false)

	var msg winMsg
	for {
		r, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
		if int32(r) <= 0 {
			return
		}
		if d, _, _ := procIsDialogMessageW.Call(u.hwnd, uintptr(unsafe.Pointer(&msg))); d != 0 {
			continue
		}
		_, _, _ = procTranslateMessage.Call(uintptr(unsafe.Pointer(&msg)))
		_, _, _ = procDispatchMessageW.Call(uintptr(unsafe.Pointer(&msg)))
	}
}

func (u *winUI) loadTheme() {
	var hc palette
	high := systemHighContrast()
	if high {
		hc = hcPalette(sysColor(5), sysColor(8), sysColor(13), sysColor(14))
	}
	u.theme = choosePalette(u.settings.Theme, u.settings.Dim, systemUsesDark(), high, hc)
	u.c.dropBrushes()
	if u.editBrush != 0 {
		_, _, _ = procDeleteObject.Call(u.editBrush)
	}
	u.editBrush, _, _ = procCreateSolidBrush.Call(colorRef(u.theme.surface))
}

func systemHighContrast() bool {
	hc := struct {
		size, flags uint32
		scheme      uintptr
	}{}
	hc.size = uint32(unsafe.Sizeof(hc))
	r, _, _ := procSystemParametersInfoW.Call(0x0042, uintptr(hc.size), uintptr(unsafe.Pointer(&hc)), 0) // SPI_GETHIGHCONTRAST
	return r != 0 && hc.flags&1 != 0
}

func sysColor(i uintptr) uint32 {
	r, _, _ := procGetSysColor.Call(i)
	return uint32(colorRef(uint32(r))) // the same swap of red and blue works both ways
}

func (u *winUI) applyTheme() {
	u.loadTheme()
	u.applyTitleBar()
	u.applyListTheme()
	for _, c := range u.controls {
		_, _, _ = procInvalidateRect.Call(c.hwnd, 0, 0)
	}
	for _, h := range []uintptr{u.search, u.note, u.list} {
		if h != 0 {
			_, _, _ = procInvalidateRect.Call(h, 0, 1)
		}
	}
	u.invalidateAll()
}

func (u *winUI) setThemeMode(mode string) {
	u.settings.Theme = mode
	if err := SaveSettings(u.dataDir, u.settings); err != nil {
		u.setMsg("Theme preference couldn't be saved: "+err.Error(), true)
	}
	u.applyTheme()
}

// applyTitleBar colors the title bar to match the field. Windows 11 takes any
// color. Windows 10 refuses, and gets its plain dark or light bar.
func (u *winUI) applyTitleBar() {
	if procDwmSetWindowAttribute.Find() != nil {
		return
	}
	set := func(attr uintptr, v uint32) bool {
		r, _, _ := procDwmSetWindowAttribute.Call(u.hwnd, attr, uintptr(unsafe.Pointer(&v)), 4)
		return int32(r) >= 0
	}
	t := u.theme
	const windowsOwn = 0xFFFFFFFF
	caption, text := uint32(colorRef(t.field)), uint32(colorRef(t.fieldInk))
	if t.hc {
		caption, text = windowsOwn, windowsOwn
	}
	dark := t.dark
	if set(35, caption) && !t.hc {
		dark = t.fieldDark() // picks light or dark window buttons
	}
	set(36, text)
	var d uint32
	if dark {
		d = 1
	}
	set(20, d)
}

func (u *winUI) applyListTheme() {
	name := "Explorer"
	if u.theme.dark {
		name = "DarkMode_Explorer"
	}
	if procSetWindowTheme.Find() == nil && u.list != 0 {
		_, _, _ = procSetWindowTheme.Call(u.list, uintptr(unsafe.Pointer(wstr(name))), 0)
	}
	t := u.theme
	send(u.list, lvmSetBkColor, 0, colorRef(t.bg))
	send(u.list, lvmSetTextBkColor, 0, colorRef(t.bg))
	send(u.list, lvmSetTextColor, 0, colorRef(t.ink))
}

func (u *winUI) makeFonts() {
	if u.fBody != 0 {
		_, _, _ = procDeleteObject.Call(u.fBody)
	}
	u.fBody, _, _ = procCreateFontW.Call(uintptr(int64(-int64(u.S(15)))), 0, 0, 0, 400, 0, 0, 0, 1, 0, 0, 5, 0,
		uintptr(unsafe.Pointer(wstr(body))))
	for _, c := range u.controls {
		send(c.hwnd, wmSetFont, u.fBody, 1)
	}
	for _, e := range []uintptr{u.search, u.note, u.list} {
		send(e, wmSetFont, u.fBody, 1)
	}
	// A list row is as tall as its small pictures, so an empty one makes room for
	// two lines.
	old := u.rowImages
	u.rowImages, _, _ = procImageListCreate.Call(1, uintptr(u.S(rowH)), 0, 1, 1)
	send(u.list, 0x1003, 1, u.rowImages) // LVM_SETIMAGELIST, small
	if old != 0 {
		_, _, _ = procImageListDestroy.Call(old)
	}
}

// ---- Controls ----

var buttonProc = syscall.NewCallback(func(hwnd, msg, wParam, lParam uintptr) uintptr {
	u := theUI
	c := u.byHwnd[hwnd]
	if c == nil {
		r, _, _ := procDefWindowProcW.Call(hwnd, msg, wParam, lParam)
		return r
	}
	switch uint32(msg) {
	case wmMouseMove:
		if !c.hover {
			c.hover = true
			tm := trackMouse{dwFlags: tmeLeave, hwnd: hwnd}
			tm.cbSize = uint32(unsafe.Sizeof(tm))
			_, _, _ = procTrackMouseEvent.Call(uintptr(unsafe.Pointer(&tm)))
			_, _, _ = procInvalidateRect.Call(hwnd, 0, 0)
		}
	case wmMouseLeave:
		c.hover = false
		_, _, _ = procInvalidateRect.Call(hwnd, 0, 0)
	case wmEraseBkgnd:
		return 1
	case wmLButtonDbl:
		msg = wmLButtonDown
	}
	r, _, _ := procCallWindowProcW.Call(c.orig, hwnd, msg, wParam, lParam)
	return r
})

// headProc draws the strip of column names and gives it its height.
var headProc = syscall.NewCallback(func(hwnd, msg, wParam, lParam uintptr) uintptr {
	u := theUI
	switch uint32(msg) {
	case wmEraseBkgnd:
		return 1
	case wmPaint:
		var ps paintStruct
		dc, _, _ := procBeginPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
		var all winRect
		_, _, _ = procGetClientRect.Call(hwnd, uintptr(unsafe.Pointer(&all)))
		if all.w() > 0 && all.h() > 0 {
			u.drawListHead(dc, all)
		}
		_, _, _ = procEndPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
		return 0
	}
	r, _, _ := procCallWindowProcW.Call(u.headOrig, hwnd, msg, wParam, lParam)
	if uint32(msg) == 0x1205 && lParam != 0 { // HDM_LAYOUT: a RECT and a WINDOWPOS
		lay := (*[2]uintptr)(ptr(lParam))
		h := u.S(headH)
		(*winRect)(ptr(lay[0])).t = h
		*(*int32)(ptr(lay[1] + 28)) = h
	}
	return r
})

func (u *winUI) addButton(id, kind int, text string) *control {
	h, _, _ := procCreateWindowExW.Call(0, uintptr(unsafe.Pointer(wstr("BUTTON"))), uintptr(unsafe.Pointer(wstr(text))),
		wsChild|wsVisible|wsTabStop|bsOwnerDraw, 0, 0, 10, 10, u.hwnd, uintptr(id), u.instance, 0)
	c := &control{hwnd: h, id: id, kind: kind, text: text}
	u.controls[id] = c
	u.byHwnd[h] = c
	c.orig, _, _ = procSetWindowLongPtrW.Call(h, gwlpWndProc, buttonProc)
	send(h, wmSetFont, u.fBody, 1)
	return c
}

func (u *winUI) addEdit(id int, cue string) uintptr {
	h, _, _ := procCreateWindowExW.Call(0, uintptr(unsafe.Pointer(wstr("EDIT"))), uintptr(unsafe.Pointer(wstr(""))),
		wsChild|wsVisible|wsTabStop|esAutoHScroll, 0, 0, 10, 10, u.hwnd, uintptr(id), u.instance, 0)
	send(h, wmSetFont, u.fBody, 1)
	send(h, emSetCueBanner, 1, uintptr(unsafe.Pointer(wstr(cue))))
	return h
}

func (u *winUI) createControls() {
	u.addButton(idTabApp, kindTab, "AppData").on = true
	u.addButton(idTabProg, kindTab, "Program Files")
	u.addButton(idLeftover, kindFilter, "Left over").on = true
	u.addButton(idUnsure, kindFilter, "Not sure")
	u.addButton(idEmpty, kindFilter, "Empty")
	u.addButton(idAll, kindFilter, "Everything")
	u.addButton(idRescan, kindField, "Scan again")
	u.addButton(idStop, kindField, "Stop")
	u.addButton(idMore, kindField, "•••")
	u.addButton(idOpen, kindPrimary, "Open folder")
	u.addButton(idLookup, kindSecondary, "Look it up")
	u.addButton(idUseThis, kindToggle, "I use this")
	u.addButton(idDelete, kindPrimary, "Delete checked")
	u.addButton(idRight, kindMark, "Right")
	u.addButton(idWrong, kindMark, "Wrong")
	u.search = u.addEdit(idSearch, "Search")
	u.note = u.addEdit(idNote, "What is it really? (optional)")

	h, _, _ := procCreateWindowExW.Call(0, uintptr(unsafe.Pointer(wstr("SysListView32"))), uintptr(unsafe.Pointer(wstr(""))),
		wsChild|wsVisible|wsTabStop|lvsReport|lvsSingleSel|lvsShowSel|lvsOwnerData, 0, 0, 10, 10, u.hwnd, idList, u.instance, 0)
	u.list = h
	send(h, wmSetFont, u.fBody, 1)
	send(h, lvmSetExtStyle, 0, 0x20|0x10000) // full row select, double buffer
	for i, title := range colTitles {
		col := lvColumn{mask: 0x1 | 0x2 | 0x4 | 0x8, cx: u.S(100), pszText: wstr(title), iSubItem: int32(i)}
		if i == colSize {
			col.fmt = 0 // headers are drawn left aligned, so keep values under them
		}
		send(h, lvmInsertColumnW, uintptr(i), uintptr(unsafe.Pointer(&col)))
	}
	u.header = send(h, lvmGetHeader, 0, 0)
	// The columns fill the list exactly, so there's nothing to drag.
	st, _, _ := procGetWindowLongPtrW.Call(u.header, ^uintptr(15))
	_, _, _ = procSetWindowLongPtrW.Call(u.header, ^uintptr(15), st|0x800) // HDS_NOSIZING
	u.headOrig, _, _ = procSetWindowLongPtrW.Call(u.header, gwlpWndProc, headProc)
}

// move puts a control in its place, redrawn there. Windows would otherwise slide the
// old picture along and leave pieces of it behind.
func (u *winUI) move(h uintptr, r winRect) {
	_, _, _ = procSetWindowPos.Call(h, 0, uintptr(r.l), uintptr(r.t), uintptr(r.w()), uintptr(r.h()), 0x4|0x10|0x100) // no z-order, activation or copied bits
}

func (u *winUI) show(h uintptr, on bool) {
	cmd := uintptr(swHide)
	if on {
		cmd = swShow
	}
	_, _, _ = procShowWindow.Call(h, cmd)
}

// ---- Filtering and sorting ----

func (u *winUI) selected() *Folder {
	for _, f := range u.view {
		if f.Rel == u.selPath {
			return f
		}
	}
	return nil
}

func (u *winUI) editText(h uintptr) string {
	n, _, _ := procGetWindowTextLengthW.Call(h)
	buf := make([]uint16, n+1)
	_, _, _ = procGetWindowTextW.Call(h, uintptr(unsafe.Pointer(&buf[0])), n+1)
	return syscall.UTF16ToString(buf)
}

func (u *winUI) checkText(f *Folder) string {
	if m, ok := u.marks[markKey(f)]; ok {
		if m.Right {
			return "Right"
		}
		return "Wrong"
	}
	return ""
}

func (u *winUI) filterVerdict() *Verdict {
	var v Verdict
	switch u.filter {
	case idLeftover:
		v = VerdictLeftover
	case idUnsure:
		v = VerdictUnsure
	case idInUse:
		v = VerdictInUse
	case idWindows:
		v = VerdictWindows
	case idEmpty:
		v = VerdictEmpty
	default:
		return nil
	}
	return &v
}

func (u *winUI) redrawList() {
	if u.list == 0 {
		return
	}
	if len(u.view) > 0 {
		// RDW_INVALIDATE|RDW_ERASE|RDW_ALLCHILDREN|RDW_UPDATENOW forces an immediate clean repaint
		// after virtual item-count changes so stale rows cannot linger under double buffering.
		_, _, _ = procRedrawWindow.Call(u.list, 0, 0, 0x1|0x4|0x80|0x100)
	}
	if u.header != 0 {
		_, _, _ = procInvalidateRect.Call(u.header, 0, 1)
	}
}

func (u *winUI) rebuildView() {
	view := FilterFolders(u.all, u.filterVerdict(), u.editText(u.search), u.sortCol, u.sortAsc, u.checked)
	u.view, u.biggest = view, 0
	for _, f := range view {
		u.biggest = max(u.biggest, f.Size)
	}
	// Clear prior virtual-list selection/focus before changing the item count.
	clear := lvItem{stateMask: 0x3, state: 0}
	send(u.list, lvmSetItemState, ^uintptr(0), uintptr(unsafe.Pointer(&clear)))
	send(u.list, lvmSetItemCount, uintptr(len(view)), 0x2)
	var found int
	found, u.selPath = SelectAfterRebuild(view, u.selPath)
	if found >= 0 {
		it := lvItem{stateMask: 0x3, state: 0x3}
		send(u.list, lvmSetItemState, uintptr(found), uintptr(unsafe.Pointer(&it)))
		send(u.list, lvmEnsureVisible, uintptr(found), 0)
	}
	u.syncSelected()
	u.layout()
	u.fitColumns() // the scrollbar may have just appeared or gone away
	u.redrawList()
	u.invalidateAll()
	_, _, _ = procUpdateWindow.Call(u.hwnd)
}

func (u *winUI) syncSelected() {
	u.loadingUI = true
	text := ""
	if f := u.selected(); f != nil {
		m, ok := u.marks[markKey(f)]
		u.controls[idRight].on = ok && m.Right
		u.controls[idWrong].on = ok && !m.Right
		text = m.Actual
	} else {
		u.controls[idRight].on, u.controls[idWrong].on = false, false
	}
	_, _, _ = procSetWindowTextW.Call(u.note, uintptr(unsafe.Pointer(wstr(text))))
	u.loadingUI = false
	_, _, _ = procInvalidateRect.Call(u.controls[idRight].hwnd, 0, 0)
	_, _, _ = procInvalidateRect.Call(u.controls[idWrong].hwnd, 0, 0)
}

func (u *winUI) updateCounts() {
	u.sum = Summarize(u.all)
	set := func(id int, label string, n int) {
		c := u.controls[id]
		c.text, c.count = label, commas(n)
		_, _, _ = procSetWindowTextW.Call(c.hwnd, uintptr(unsafe.Pointer(wstr(label+", "+c.count)))) // for screen readers
		_, _, _ = procInvalidateRect.Call(c.hwnd, 0, 0)
	}
	u.tiles, u.hoverTile = mapTiles(u.all), -1
	set(idLeftover, "Left over", u.sum.Counts[VerdictLeftover])
	set(idUnsure, "Not sure", u.sum.Counts[VerdictUnsure])
	set(idEmpty, "Empty", u.sum.Counts[VerdictEmpty])
	set(idAll, "Everything", u.sum.Folders)
}

// ---- Scanning ----

func (u *winUI) startScan(forceSearch bool) {
	if u.scanning {
		return
	}
	u.scanning, u.msg, u.msgErr = true, "", false
	u.stop = &atomic.Bool{}
	u.stage = "Checking what's installed on this PC..."
	u.prog, u.step = Progress{}, 0
	u.layout()
	u.invalidateAll()
	stop := u.stop
	go func() {
		var inv *Inventory
		var result, progs []*Folder
		errText := ""
		func() {
			defer func() {
				if r := recover(); r != nil {
					errText = fmt.Sprint(r)
				}
			}()
			appRoots, progRoots := AppDataRoots(), ProgramFilesRoots()
			if demoMode {
				appRoots, progRoots, inv = demoSetup()
			} else {
				inv = LoadInventory(forceSearch, stop, func(stage, current string) {
					u.progMu.Lock()
					u.stage = stage
					u.prog = Progress{Current: current}
					u.progMu.Unlock()
					u.postProgress()
				})
			}
			u.progMu.Lock()
			u.stage, u.step = "Reading AppData folders...", 1
			u.progMu.Unlock()
			u.postProgress()
			report := func(p Progress) {
				u.progMu.Lock()
				u.prog = p
				u.progMu.Unlock()
				u.postProgress()
			}
			result = Scan(appRoots, inv, stop, report, ReadProduct)
			if !stop.Load() {
				u.progMu.Lock()
				u.stage, u.step = "Reading Program Files folders...", 2
				u.prog = Progress{}
				u.progMu.Unlock()
				u.postProgress()
				progs = ScanProgramFiles(progRoots, inv, stop, report, ReadProduct)
				CrossReference(result, progs, time.Now())
				demoPolish(result, progs)
			}
		}()
		u.progMu.Lock()
		u.scanResult, u.scanProgs, u.scanInv, u.scanCanceled, u.scanErr = result, progs, inv, stop.Load(), errText
		u.progMu.Unlock()
		_, _, _ = procPostMessageW.Call(u.hwnd, wmScanDone, 0, 0)
	}()
}

func (u *winUI) postProgress() {
	if u.progPending.CompareAndSwap(false, true) {
		_, _, _ = procPostMessageW.Call(u.hwnd, wmScanProgress, 0, 0)
	}
}

func (u *winUI) finishScan() {
	u.progMu.Lock()
	result, progs, inv, canceled, errText := u.scanResult, u.scanProgs, u.scanInv, u.scanCanceled, u.scanErr
	u.progMu.Unlock()
	u.scanning = false
	u.now = time.Now()
	switch {
	case errText != "":
		u.msg, u.msgErr = "The scan stopped because of an error: "+errText, true
	case canceled:
		u.msg, u.msgErr = "Scan stopped. The list shows only the folders that finished.", false
	case len(result) == 0:
		u.msg, u.msgErr = "FolderTrace couldn't find any AppData folders to read.", true
	}
	u.allApp, u.allProg = result, progs
	ApplyUseMarks(u.allApp, u.uses, u.now)
	ApplyUseMarks(u.allProg, u.uses, u.now)
	u.checked = map[string]bool{}
	u.all = result
	if u.tab == idTabProg {
		u.all = progs
	}
	u.warns = nil
	if inv != nil {
		u.warns = inv.Warnings
	}
	if len(u.warns) > 0 && u.msg == "" {
		u.msg, u.msgErr = u.warns[0], true
	}
	u.updateCounts()
	u.rebuildView()
}

// ---- Actions ----

func copyUTF16(dst []uint16, s string) {
	u, err := syscall.UTF16FromString(s)
	if err != nil {
		return
	}
	if len(u) > len(dst) {
		u = u[:len(dst)]
		u[len(u)-1] = 0
	}
	copy(dst, u)
}

func (u *winUI) setMsg(s string, isErr bool) {
	u.msg, u.msgErr = s, isErr
	u.layout() // the message bar may have come or gone
	_, _, _ = procInvalidateRect.Call(u.hwnd, 0, 0)
}

func (u *winUI) copyPath(s string) bool {
	text, err := syscall.UTF16FromString(s)
	if err != nil {
		return false
	}
	if r, _, _ := procOpenClipboard.Call(u.hwnd); r == 0 {
		return false
	}
	defer procCloseClipboard.Call()
	_, _, _ = procEmptyClipboard.Call()
	size := uintptr(len(text) * 2)
	h, _, _ := procGlobalAlloc.Call(2, size)
	if h == 0 {
		return false
	}
	p, _, _ := procGlobalLock.Call(h)
	if p == 0 {
		_, _, _ = procGlobalFree.Call(h)
		return false
	}
	copy(unsafe.Slice((*uint16)(ptr(p)), len(text)), text)
	_, _, _ = procGlobalUnlock.Call(h)
	if r, _, _ := procSetClipboardData.Call(13, h); r == 0 {
		_, _, _ = procGlobalFree.Call(h)
		return false
	}
	return true
}

// openLink opens a web page in the browser: FolderTrace's own pages, or a search the
// person asked for with Look it up. The app
// itself still never connects to the internet.
func (u *winUI) openLink(url string) {
	r, _, _ := procShellExecuteW.Call(u.hwnd, uintptr(unsafe.Pointer(wstr("open"))), uintptr(unsafe.Pointer(wstr(url))), 0, 0, 1)
	if r > 32 {
		return
	}
	switch {
	case strings.HasPrefix(url, "mailto:"):
		u.setMsg("Windows couldn't open an email app. You can write to "+SupportEmail+".", true)
	case strings.HasPrefix(url, "ms-windows-store:"):
		u.setMsg("Windows couldn't open the Microsoft Store. You can rate FolderTrace on its Store page.", true)
	default:
		u.setMsg("Windows couldn't open your browser. The page is "+url, true)
	}
}

// toggleUseThis marks the selected folder as one the person uses, or takes that back.
func (u *winUI) toggleUseThis() {
	f := u.selected()
	if f == nil || f.Verdict == VerdictWindows {
		return
	}
	key := markKey(f)
	if f.UserSaid {
		delete(u.uses, key)
	} else {
		u.uses[key] = NewUseMark(f, u.now)
	}
	saveErr := SaveUseMarks(u.dataDir, u.uses)
	ApplyUseMarks([]*Folder{f}, u.uses, u.now)
	if f.UserSaid {
		delete(u.checked, f.Path)
	}
	u.updateCounts()
	u.rebuildView()
	u.afterToggle()
	if saveErr != nil {
		u.setMsg("Your mark couldn't be saved: "+saveErr.Error(), true)
	} else if f.UserSaid && u.selected() != f {
		label := f.Owner
		if !f.Identified {
			label = f.Rel
		}
		u.setMsg("Marked \""+label+"\" as In use. You'll find it under Everything.", false)
	}
}

func (u *winUI) sendFeedback() {
	switch askFeedback(u.hwnd) {
	case feedbackWeb:
		u.openLink(FeedbackURL)
	case feedbackCopyEmail:
		if u.copyPath(SupportEmail) {
			u.setMsg("Copied "+SupportEmail+". Paste it into your email app.", false)
		} else {
			u.setMsg("Couldn't copy "+SupportEmail+". Another app may be using the clipboard.", true)
		}
	case feedbackMailApp:
		u.openLink(FeedbackMailto())
	}
}

// askForReviewOnce shows the one-time Rate it / Send feedback / Not now box. It runs
// after every successful cleanup but only ever shows once, and it records that before
// opening so nothing can make it come back.
func (u *winUI) askForReviewOnce() {
	if !ReviewPromptDue(u.dataDir) || !MarkReviewPromptShown(u.dataDir) {
		return
	}
	switch askReview(u.hwnd) {
	case reviewRate:
		u.openLink(ReviewURL)
	case reviewFeedback:
		u.sendFeedback()
	}
}

func (u *winUI) openFolder(f *Folder) {
	if _, err := os.Stat(f.Path); err != nil {
		u.setMsg("That folder is no longer there. Choose Scan again to refresh the list.", true)
		return
	}
	r, _, _ := procShellExecuteW.Call(u.hwnd, uintptr(unsafe.Pointer(wstr("open"))), uintptr(unsafe.Pointer(wstr(f.Path))), 0, 0, 1)
	if r <= 32 {
		u.setMsg("Windows couldn't open that folder.", true)
	}
}

func (u *winUI) saveDialog() (string, bool) {
	buf := make([]uint16, 1024)
	copyUTF16(buf, "FolderTrace report.csv")
	filter, _ := syscall.UTF16FromString("CSV report (*.csv)\x01*.csv\x01")
	for i := range filter {
		if filter[i] == 1 {
			filter[i] = 0
		}
	}
	filter = append(filter, 0)
	ofn := openFileName{hwndOwner: u.hwnd, lpstrFilter: &filter[0], nFilterIndex: 1, lpstrFile: &buf[0], nMaxFile: uint32(len(buf)),
		lpstrTitle: wstr("Save report"), lpstrDefExt: wstr("csv"), Flags: 0x2 | 0x8 | 0x800}
	ofn.lStructSize = uint32(unsafe.Sizeof(ofn))
	r, _, _ := procGetSaveFileNameW.Call(uintptr(unsafe.Pointer(&ofn)))
	return syscall.UTF16ToString(buf), r != 0
}

func (u *winUI) saveMarks() {
	if err := SaveMarks(u.dataDir, u.marks); err != nil {
		u.setMsg("Your check couldn't be saved: "+err.Error(), true)
	}
}

func (u *winUI) setMark(right bool) {
	f := u.selected()
	if f == nil {
		return
	}
	key := markKey(f)
	cur, had := u.marks[key]
	if had && cur.Right == right {
		delete(u.marks, key) // pressing the same answer again clears it
	} else {
		cur.Right = right
		if right {
			cur.Actual = ""
		}
		u.marks[key] = cur
	}
	u.saveMarks()
	u.syncSelected()
	u.layout()
	if n := len(u.view); n > 0 {
		send(u.list, lvmRedrawItems, 0, uintptr(n-1))
	}
	u.invalidateAll()
	if m, ok := u.marks[key]; ok && !m.Right {
		_, _, _ = procSetFocus.Call(u.note)
	}
}

// setTab switches between AppData and Program Files. Each keeps the same filters.
func (u *winUI) setTab(id int) {
	if u.scanning {
		return
	}
	u.tab = id
	u.all = u.allApp
	if id == idTabProg {
		u.all = u.allProg
	}
	for _, other := range []int{idTabApp, idTabProg} {
		c := u.controls[other]
		c.on = other == id
		_, _, _ = procInvalidateRect.Call(c.hwnd, 0, 0)
	}
	u.updateCounts()
	u.rebuildView()
	u.invalidateAll()
}

func (u *winUI) setFilter(id int) {
	u.filter = id
	for _, other := range []int{idAll, idLeftover, idUnsure, idEmpty} {
		c := u.controls[other]
		c.on = other == id
		_, _, _ = procInvalidateRect.Call(c.hwnd, 0, 0)
	}
	u.rebuildView()
}

func (u *winUI) onCommand(id int) {
	switch id {
	case 2: // Esc
		_, _, _ = procSetWindowTextW.Call(u.search, uintptr(unsafe.Pointer(wstr(""))))
	case idAll, idLeftover, idUnsure, idInUse, idWindows, idEmpty:
		u.msg, u.msgErr = "", false
		u.setFilter(id)
	case idTabApp, idTabProg:
		u.msg, u.msgErr = "", false
		u.setTab(id)
	case idMore:
		u.showMenu()
	case idDelete:
		u.deleteChecked()
	case idRescan:
		u.startScan(false)
	case idSearchDrives:
		u.startScan(true)
	case idStop:
		if u.stop != nil {
			u.stop.Store(true)
			u.progMu.Lock()
			u.stage = "Stopping..."
			u.progMu.Unlock()
			u.invalidateAll()
		}
	case idSave:
		both := append(append([]*Folder{}, u.allApp...), u.allProg...)
		if len(both) == 0 {
			u.setMsg("There's nothing to save yet.", true)
			return
		}
		if path, ok := u.saveDialog(); ok {
			if err := os.WriteFile(path, ReportCSV(both, u.marks, u.now), 0o644); err != nil {
				u.setMsg("The report couldn't be saved: "+err.Error(), true)
			} else {
				u.setMsg("Report saved to "+path, false)
			}
		}
	case idOpen:
		if f := u.selected(); f != nil {
			u.openFolder(f)
		}
	case idLookup:
		if f := u.selected(); f != nil {
			u.openLink(lookupURL(f))
		}
	case idFeedback:
		u.sendFeedback()
	case idRate:
		u.openLink(ReviewURL)
	case idUseThis:
		u.toggleUseThis()
	case idMoreApps:
		u.openLink(MoreAppsURL)
	case idThemeAuto:
		u.setThemeMode("auto")
	case idThemeLight:
		u.setThemeMode("light")
	case idThemeDark:
		u.setThemeMode("dark")
	case idThemeDim:
		u.settings.Dim = !u.settings.Dim
		u.setThemeMode(u.settings.Theme)
	case idSortFolder:
		u.sortBy(colFolder)
	case idCopy:
		if f := u.selected(); f != nil {
			if u.copyPath(f.Path) {
				u.setMsg("Path copied.", false)
			} else {
				u.setMsg("The path couldn't be copied. Another app may be using the clipboard.", true)
			}
		}
	case idRight:
		u.setMark(true)
	case idWrong:
		u.setMark(false)
	}
}

// toggle checks or unchecks one folder. Windows' own folders can't be checked.
func (u *winUI) toggle(f *Folder) {
	if f.Verdict == VerdictWindows {
		u.setMsg("Windows and shared folders can't be removed from here.", true)
		return
	}
	if u.checked[f.Path] {
		delete(u.checked, f.Path)
	} else {
		u.checked[f.Path] = true
	}
	u.afterToggle()
}

// toggleAll checks every folder in view, or unchecks them if they're all checked.
func (u *winUI) toggleAll() {
	all := true
	for _, f := range u.view {
		if f.Verdict != VerdictWindows && !u.checked[f.Path] {
			all = false
		}
	}
	for _, f := range u.view {
		if f.Verdict == VerdictWindows {
			continue
		}
		if all {
			delete(u.checked, f.Path)
		} else {
			u.checked[f.Path] = true
		}
	}
	u.afterToggle()
}

// sortBy sorts the list by one column, or turns it around if it already is.
func (u *winUI) sortBy(col int) {
	if u.sortCol == col {
		u.sortAsc = !u.sortAsc
	} else {
		u.sortCol = col
		u.sortAsc = col == colFolder || col == colOwner || col == colStatus || col == colChanged
	}
	u.rebuildView()
}

func (u *winUI) checkedFolders() []*Folder {
	var out []*Folder
	for _, f := range append(append([]*Folder{}, u.allApp...), u.allProg...) {
		if u.checked[f.Path] {
			out = append(out, f)
		}
	}
	return out
}

func (u *winUI) afterToggle() {
	picked := u.checkedFolders()
	var size int64
	for _, f := range picked {
		size += f.Size
	}
	c := u.controls[idDelete]
	c.text = fmt.Sprintf("Delete checked (%d, %s)", len(picked), FormatSize(size))
	if n := len(u.view); n > 0 {
		send(u.list, lvmRedrawItems, 0, uintptr(n-1))
	}
	u.layout()
	_, _, _ = procInvalidateRect.Call(c.hwnd, 0, 0)
	_, _, _ = procInvalidateRect.Call(u.header, 0, 0)
	u.invalidateAll()
}

// deleteChecked confirms, then moves the checked folders to the Recycle Bin.
func (u *winUI) deleteChecked() {
	picked := u.checkedFolders()
	if len(picked) == 0 {
		return
	}
	var size int64
	inUse, saves, progs := 0, 0, 0
	for _, f := range picked {
		size += f.Size
		if f.Verdict == VerdictInUse {
			inUse++
		}
		if f.Saves || f.Profile {
			saves++
		}
		if f.Program {
			progs++
		}
	}
	text := fmt.Sprintf("Move %d folders (%s) to the Recycle Bin?", len(picked), FormatSize(size))
	if len(picked) == 1 {
		text = fmt.Sprintf("Move %s (%s) to the Recycle Bin?", picked[0].Rel, FormatSize(size))
	}
	var warn []string
	if inUse > 0 {
		warn = append(warn, fmt.Sprintf("%d of them belong to programs that are still installed. Those programs may break or lose settings.", inUse))
	}
	if saves > 0 {
		warn = append(warn, fmt.Sprintf("%d may hold game saves or sign-ins.", saves))
	}
	if progs > 0 {
		warn = append(warn, "Program Files folders need administrator permission, so Windows may ask.")
	}
	if len(warn) > 0 {
		text += "\n\n" + strings.Join(warn, "\n")
	}
	if len(picked) == 1 {
		text += "\n\nYou can put it back from the Recycle Bin."
	} else {
		text += "\n\nYou can put them back from the Recycle Bin."
	}
	r, _, _ := procMessageBoxW.Call(u.hwnd, uintptr(unsafe.Pointer(wstr(text))), uintptr(unsafe.Pointer(wstr("Delete checked folders"))), 0x1|0x30|0x100)
	if r != 1 { // OK
		return
	}
	var failed, refused []string
	var freed, freedCache int64
	canceled := false
	gone := map[*Folder]bool{}
	for _, f := range picked {
		if f.Loose || f.Verdict == VerdictWindows {
			continue
		}
		res, why := recycle(u.hwnd, f.Path, f.Size)
		switch res {
		case recycled:
			gone[f] = true
			freed += f.Size
			freedCache += f.CacheBytes
			delete(u.checked, f.Path)
		case recycleRefused:
			refused = append(refused, f.Rel+" ("+why+")")
		case recycleCanceled:
			canceled = true
		default:
			failed = append(failed, f.Rel)
		}
		if canceled {
			break
		}
	}
	u.allApp, u.allProg = RemoveFolders(u.allApp, gone), RemoveFolders(u.allProg, gone)
	u.all = u.allApp
	if u.tab == idTabProg {
		u.all = u.allProg
	}
	u.updateCounts()
	u.rebuildView()
	u.afterToggle()
	noun := "folders"
	if len(gone) == 1 {
		noun = "folder"
	}
	msg := fmt.Sprintf("Moved %d %s (%s) to the Recycle Bin.", len(gone), noun, FormatSize(freed))
	if note := CacheNote(freed, freedCache); note != "" {
		msg += " " + note
	}
	var problems []string
	if canceled {
		problems = append(problems, "You stopped it, so the rest were left alone.")
	}
	if len(refused) > 0 {
		problems = append(problems, "Left alone because they can't go to the Recycle Bin, and FolderTrace never deletes permanently: "+strings.Join(refused, ", ")+".")
	}
	if len(failed) > 0 {
		problems = append(problems, fmt.Sprintf("%d couldn't be removed, maybe because a program is using them: %s.", len(failed), strings.Join(failed, ", ")))
	}
	if len(gone) > 0 {
		u.stats, _ = AddCleanup(u.dataDir, freed, len(gone))
		u.invalidateAll()
	}
	if len(problems) == 0 {
		u.setMsg(msg, false)
		_, _, _ = procUpdateWindow.Call(u.hwnd)
		if len(gone) > 0 {
			u.askForReviewOnce()
		}
	} else {
		u.setMsg(msg+" "+strings.Join(problems, " "), true)
		_, _, _ = procUpdateWindow.Call(u.hwnd)
	}
}

// showMenu holds the things people need now and then, so they don't crowd the screen.
func (u *winUI) showMenu() {
	menu, _, _ := procCreatePopupMenu.Call()
	if menu == 0 {
		return
	}
	defer procDestroyMenu.Call(menu)
	add := func(id int, text string) {
		_, _, _ = procAppendMenuW.Call(menu, 0, uintptr(id), uintptr(unsafe.Pointer(wstr(text))))
	}
	addCheck := func(id int, text string, on bool) {
		flags := uintptr(0)
		if on {
			flags = 0x8 // MF_CHECKED
		}
		_, _, _ = procAppendMenuW.Call(menu, flags, uintptr(id), uintptr(unsafe.Pointer(wstr(text))))
	}
	add(idSave, "Save report...")
	if u.selected() != nil {
		add(idCopy, "Copy folder path")
		add(idLookup, "Look it up on the web")
	}
	_, _, _ = procAppendMenuW.Call(menu, 0x800, 0, 0) // separator
	add(idSearchDrives, "Search all drives for programs")
	addCheck(idSortFolder, "Sort by folder path", u.sortCol == colFolder)
	_, _, _ = procAppendMenuW.Call(menu, 0x800, 0, 0) // separator
	mode := u.settings.Theme
	if mode != "light" && mode != "dark" {
		mode = "auto"
	}
	addCheck(idThemeAuto, "Theme: Match Windows", mode == "auto")
	addCheck(idThemeLight, "Theme: Light", mode == "light")
	addCheck(idThemeDark, "Theme: Dark", mode == "dark")
	addCheck(idThemeDim, "Dim the color", u.settings.Dim)
	_, _, _ = procAppendMenuW.Call(menu, 0x800, 0, 0) // separator
	add(idRate, "Rate && review FolderTrace")
	add(idFeedback, "Send feedback")
	add(idMoreApps, "More from Second Shift Software")
	var rc winRect
	_, _, _ = procGetWindowRect.Call(u.controls[idMore].hwnd, uintptr(unsafe.Pointer(&rc)))
	cmd, _, _ := procTrackPopupMenu.Call(menu, 0x100|0x8, uintptr(rc.r), uintptr(rc.b), 0, u.hwnd, 0)
	if cmd != 0 {
		u.onCommand(int(cmd))
	}
}

func (u *winUI) cellText(f *Folder, col int) string {
	switch col {
	case colPick:
		if f.Verdict == VerdictWindows {
			return ""
		}
		if u.checked[f.Path] {
			return "☑"
		}
		return "☐"
	case colFolder:
		return f.Rel
	case colOwner:
		return f.Owner
	case colStatus:
		if f.UserSaid {
			return "In use (you said)"
		}
		return f.Verdict.String()
	case colSize:
		return FormatSize(f.Size)
	case colChanged:
		return FormatAge(f.Newest, u.now)
	}
	return ""
}

func (u *winUI) onNotify(lParam uintptr) uintptr {
	id := *(*uintptr)(ptr(lParam + 8))
	code := *(*uint32)(ptr(lParam + 16))
	if id != idList {
		return 0
	}
	switch code {
	case lvnGetDispInfoW:
		it := (*lvItem)(ptr(lParam + 24))
		if it.mask&1 != 0 && int(it.iItem) < len(u.view) && it.iItem >= 0 && it.pszText != nil && it.cchTextMax > 0 {
			copyUTF16(unsafe.Slice(it.pszText, it.cchTextMax), u.cellText(u.view[it.iItem], int(it.iSubItem)))
		}
	case lvnItemChanged:
		i := int32(int64(send(u.list, lvmGetNextItem, ^uintptr(0), 2)))
		if i >= 0 && int(i) < len(u.view) && u.view[i].Rel != u.selPath {
			u.selPath = u.view[i].Rel
			u.msg, u.msgErr = "", false // an old message would read as being about this folder
			u.caseScroll = 0
			u.syncSelected()
			u.layout()
			_, _, _ = procInvalidateRect.Call(u.list, 0, 0) // the outline moves from one row to another
			_, _, _ = procInvalidateRect.Call(u.hwnd, 0, 0)
		}
	case nmClick:
		item := int(*(*int32)(ptr(lParam + 24)))
		if sub := *(*int32)(ptr(lParam + 28)); sub == colPick && item >= 0 && item < len(u.view) {
			u.toggle(u.view[item])
		}
	case lvnKeyDown:
		if *(*uint16)(ptr(lParam + 24)) == 0x20 { // Space
			if f := u.selected(); f != nil {
				u.toggle(f)
			}
		}
	case lvnColumnClick:
		col := int(*(*int32)(ptr(lParam + 28)))
		if col == colPick {
			u.toggleAll()
			return 0
		}
		u.sortBy(col)
	case nmDblClk, nmReturn:
		if f := u.selected(); f != nil {
			u.openFolder(f)
		}
	case nmCustomDraw:
		switch *(*uint32)(ptr(lParam + 24)) {
		case 1:
			return 0x20
		case 0x10001:
			u.drawRow(*(*uintptr)(ptr(lParam + 32)), int(*(*uintptr)(ptr(lParam + 56))))
			return 4 // drawn, so Windows draws nothing more
		}
	}
	return 0
}

func windowProc(hwnd, msg, wParam, lParam uintptr) uintptr {
	u := theUI
	if u == nil || u.hwnd == 0 {
		r, _, _ := procDefWindowProcW.Call(hwnd, msg, wParam, lParam)
		return r
	}
	switch uint32(msg) {
	case wmPaint:
		u.paint()
		return 0
	case wmEraseBkgnd:
		return 1
	case wmSize:
		u.layout()
		u.invalidateAll()
		return 0
	case wmGetMinMaxInfo:
		info := (*[10]int32)(ptr(lParam))
		info[6], info[7] = u.S(1040), u.S(720)
		return 0
	case wmDrawItem:
		u.drawButton((*drawItemStruct)(ptr(lParam)))
		return 1
	case wmNotify:
		return u.onNotify(lParam)
	case wmCommand:
		code := (wParam >> 16) & 0xFFFF
		id := int(wParam & 0xFFFF)
		switch {
		case code == enChange && id == idSearch && !u.scanning && !u.loadingUI:
			u.rebuildView()
		case code == enChange && id == idNote && !u.loadingUI:
			if f := u.selected(); f != nil {
				if m, ok := u.marks[markKey(f)]; ok && !m.Right {
					m.Actual = strings.TrimSpace(u.editText(u.note))
					u.marks[markKey(f)] = m
				}
			}
		case code == enSetFocus || code == enKillFocus:
			u.invalidateAll() // the outline shows where you're typing
			if code == enKillFocus && id == idNote {
				u.saveMarks()
			}
		case code == 0:
			u.onCommand(id)
		}
		return 0
	case wmMouseMove, wmMouseLeave:
		at := -1
		if uint32(msg) == wmMouseMove {
			at = u.tileAt(float64(int16(lParam))/u.c.s, float64(int16(lParam>>16))/u.c.s)
			tm := trackMouse{dwFlags: tmeLeave, hwnd: hwnd}
			tm.cbSize = uint32(unsafe.Sizeof(tm))
			_, _, _ = procTrackMouseEvent.Call(uintptr(unsafe.Pointer(&tm)))
		}
		if at != u.hoverTile {
			u.hoverTile = at
			u.invalidateField()
		}
		return 0
	case wmLButtonDown:
		if i := u.tileAt(float64(int16(lParam))/u.c.s, float64(int16(lParam>>16))/u.c.s); i >= 0 {
			u.pickTile(u.tiles[i])
		}
		return 0
	case wmMouseWheel:
		if u.scrollCase(lParam, float64(int16(wParam>>16))) {
			return 0
		}
	case wmCtlColorEdit:
		_, _, _ = procSetTextColor.Call(wParam, colorRef(u.theme.ink))
		_, _, _ = procSetBkColor.Call(wParam, colorRef(u.theme.surface))
		return u.editBrush
	case wmDpiChanged:
		u.dpi = int32(wParam & 0xFFFF)
		r := (*winRect)(ptr(lParam))
		_, _, _ = procSetWindowPos.Call(hwnd, 0, uintptr(r.l), uintptr(r.t), uintptr(r.w()), uintptr(r.h()), 0x4|0x10)
		u.makeFonts()
		u.layout()
		u.invalidateAll()
		return 0
	case wmSettingChange:
		if lParam != 0 && syscall.UTF16ToString((*[64]uint16)(ptr(lParam))[:]) == "ImmersiveColorSet" {
			u.applyTheme()
		}
	case wmScanProgress:
		// Progress comes faster than anyone can read, so show it 15 times a second.
		_, _, _ = procSetTimer.Call(hwnd, 1, 66, 0)
		return 0
	case wmTimer:
		_, _, _ = procKillTimer.Call(hwnd, wParam)
		u.progPending.Store(false)
		if u.scanning {
			u.invalidateAll()
		}
		return 0
	case wmScanDone:
		u.finishScan()
		return 0
	case wmClose:
		if u.stop != nil {
			u.stop.Store(true)
		}
		if u.note != 0 {
			u.saveMarks()
		}
	case wmDestroy:
		_, _, _ = procPostQuitMessage.Call(0)
		return 0
	}
	r, _, _ := procDefWindowProcW.Call(hwnd, msg, wParam, lParam)
	return r
}
