//go:build windows

package main

import (
	"encoding/binary"
	"runtime"
	"syscall"
	"unsafe"
)

const (
	reviewNotNow = iota
	reviewRate
	reviewFeedback
)

const (
	feedbackCancel = iota
	feedbackWeb
	feedbackCopyEmail
	feedbackMailApp
)

type dialogChoice struct {
	id    int32
	label string
}

// TaskDialogIndirect only exists in version 6 of the common controls, which the app's
// manifest selects when the DLL is loaded by name.
var procTaskDialogIndirect = syscall.NewLazyDLL("comctl32.dll").NewProc("TaskDialogIndirect")

// showChoiceDialog displays a native TaskDialog with custom buttons, returning the
// chosen button id (or 0 if canceled / unsupported).
func showChoiceDialog(hwnd uintptr, mainText, bodyText string, choices []dialogChoice, defaultID int32) (int32, bool) {
	if procTaskDialogIndirect.Find() != nil {
		return 0, false
	}
	title := wstr("FolderTrace")
	main := wstr(mainText)
	body := wstr(bodyText)
	labels := make([]*uint16, len(choices))
	buttons := make([]byte, 12*len(choices))
	for i, c := range choices {
		labels[i] = wstr(c.label)
		binary.LittleEndian.PutUint32(buttons[i*12:], uint32(c.id))
		binary.LittleEndian.PutUint64(buttons[i*12+4:], uint64(uintptr(unsafe.Pointer(labels[i]))))
	}
	// TASKDIALOG_BUTTON and TASKDIALOGCONFIG are byte-packed, so they're laid out by hand.
	cfg := make([]byte, 160)
	put32 := func(off int, v uint32) { binary.LittleEndian.PutUint32(cfg[off:], v) }
	put64 := func(off int, v uintptr) { binary.LittleEndian.PutUint64(cfg[off:], uint64(v)) }
	put32(0, 160)                                   // cbSize
	put64(4, hwnd)                                  // hwndParent
	put32(20, 0x8|0x1000)                           // TDF_ALLOW_DIALOG_CANCELLATION | TDF_POSITION_RELATIVE_TO_WINDOW
	put64(28, uintptr(unsafe.Pointer(title)))       // pszWindowTitle
	put64(44, uintptr(unsafe.Pointer(main)))        // pszMainInstruction
	put64(52, uintptr(unsafe.Pointer(body)))        // pszContent
	put32(60, uint32(len(choices)))                 // cButtons
	put64(64, uintptr(unsafe.Pointer(&buttons[0]))) // pButtons
	put32(72, uint32(defaultID))                    // nDefaultButton
	var pressed int32
	r, _, _ := procTaskDialogIndirect.Call(uintptr(unsafe.Pointer(&cfg[0])), uintptr(unsafe.Pointer(&pressed)), 0, 0)
	runtime.KeepAlive(title)
	runtime.KeepAlive(main)
	runtime.KeepAlive(body)
	runtime.KeepAlive(labels)
	runtime.KeepAlive(buttons)
	if r != 0 {
		return 0, true
	}
	return pressed, true
}

// askReview shows the one-time prompt and returns what the person picked. Closing the
// box or pressing Esc counts as Not now.
func askReview(hwnd uintptr) int {
	const (
		idRateBtn     = 1001
		idFeedbackBtn = 1002
		idNotNowBtn   = 1003
	)
	main := "How's FolderTrace working for you?"
	body := "If you have a minute, a rating or a note about what to fix helps a lot. This is the only time FolderTrace will ask."
	pressed, ok := showChoiceDialog(hwnd, main, body, []dialogChoice{
		{idRateBtn, "Rate it"},
		{idFeedbackBtn, "Send feedback"},
		{idNotNowBtn, "Not now"},
	}, idNotNowBtn)
	if !ok {
		// No version 6 controls: fall back to a plain box with the same three choices.
		title := wstr("FolderTrace")
		text := wstr(main + "\n\nYes: rate it in the Microsoft Store\nNo: send feedback\nCancel: not now\n\nThis is the only time FolderTrace will ask.")
		r, _, _ := procMessageBoxW.Call(hwnd, uintptr(unsafe.Pointer(text)), uintptr(unsafe.Pointer(title)), 0x3|0x40|0x200)
		switch r {
		case 6:
			return reviewRate
		case 7:
			return reviewFeedback
		}
		return reviewNotNow
	}
	switch pressed {
	case idRateBtn:
		return reviewRate
	case idFeedbackBtn:
		return reviewFeedback
	}
	return reviewNotNow
}

// askFeedback lets the user pick how to send feedback without forcing a desktop mail client.
func askFeedback(hwnd uintptr) int {
	const (
		idWebBtn    = 2001
		idCopyBtn   = 2002
		idMailBtn   = 2003
		idCancelBtn = 2004
	)
	main := "How would you like to send feedback?"
	body := "You can use the quick form on secondshift.software, copy " + SupportEmail + " for webmail, or open your default email app."
	pressed, ok := showChoiceDialog(hwnd, main, body, []dialogChoice{
		{idWebBtn, "Open feedback page"},
		{idCopyBtn, "Copy support email"},
		{idMailBtn, "Open email app"},
		{idCancelBtn, "Cancel"},
	}, idWebBtn)
	if !ok {
		return feedbackWeb
	}
	switch pressed {
	case idWebBtn:
		return feedbackWeb
	case idCopyBtn:
		return feedbackCopyEmail
	case idMailBtn:
		return feedbackMailApp
	}
	return feedbackCancel
}
