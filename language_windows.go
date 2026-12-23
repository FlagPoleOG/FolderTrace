package main

import (
	"syscall"
	"unsafe"
)

const languageMenuID = 3000

// The display language is independent of the regional date/number format.
func windowsLanguage() string {
	kernel := systemDLL("kernel32.dll")
	id, _, _ := kernel.NewProc("GetUserDefaultUILanguage").Call()
	if id == 0 {
		return ""
	}
	var name [85]uint16
	n, _, _ := kernel.NewProc("LCIDToLocaleName").Call(id, uintptr(unsafe.Pointer(&name[0])), uintptr(len(name)), 0x08000000)
	if n == 0 {
		return ""
	}
	return syscall.UTF16ToString(name[:])
}

func editFace() string {
	if current.Tag == "zh-CN" {
		return hanBody
	}
	return body
}

func (u *winUI) changeLanguage(choice string) {
	if u.scanning {
		return
	}
	settings := u.settings
	settings.Language = languageChoice(choice)
	if err := SaveSettings(u.dataDir, settings); err != nil {
		u.setMsg(tr("error.language", err.Error()), true)
		return
	}
	u.settings = settings
	old := current
	setLanguage(settings.Language, windowsLanguage())
	if old == current {
		return
	}
	u.makeFonts()
	for _, c := range u.controls {
		c.text = tr(c.key)
		_, _, _ = procSetWindowTextW.Call(c.hwnd, uintptr(unsafe.Pointer(wstr(c.text))))
	}
	send(u.search, emSetCueBanner, 1, uintptr(unsafe.Pointer(wstr(tr("field.search")))))
	send(u.note, emSetCueBanner, 1, uintptr(unsafe.Pointer(wstr(tr("field.note")))))
	const lvmSetColumnW = 0x1060
	for i, title := range colTitles() {
		col := lvColumn{mask: 4, pszText: wstr(title)}
		send(u.list, lvmSetColumnW, uintptr(i), uintptr(unsafe.Pointer(&col)))
	}
	// Reasons and evidence are formatted once per scan. Replace them together
	// and use the normal rescan behavior for checks and saved marks.
	u.startScan(false)
}
