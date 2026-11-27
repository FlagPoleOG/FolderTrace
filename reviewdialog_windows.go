//go:build windows

package main

import (
	"encoding/binary"
	"syscall"
	"unsafe"
)

const (
	reviewNotNow = iota
	reviewRate
	reviewFeedback
)

// TaskDialogIndirect only exists in version 6 of the common controls, which the app's
// manifest selects when the DLL is loaded by name.
var procTaskDialogIndirect = syscall.NewLazyDLL("comctl32.dll").NewProc("TaskDialogIndirect")

// askReview shows the one-time prompt and returns what the person picked. Closing the
// box or pressing Esc counts as Not now.
func askReview(hwnd uintptr) int {
	const (
		idRateBtn     = 1001
		idFeedbackBtn = 1002
		idNotNowBtn   = 1003
	)
	title := wstr("FolderTrace")
	main := wstr("How's FolderTrace working for you?")
	body := wstr("If you have a minute, a rating or a note about what to fix helps a lot. This is the only time FolderTrace will ask.")
	labels := []*uint16{wstr("Rate it"), wstr("Send feedback"), wstr("Not now")}
	ids := []int32{idRateBtn, idFeedbackBtn, idNotNowBtn}

	if procTaskDialogIndirect.Find() != nil {
		// No version 6 controls: fall back to a plain box with the same three choices.
		text := wstr("How's FolderTrace working for you?\n\nYes: rate it in the Microsoft Store\nNo: send feedback by email\nCancel: not now\n\nThis is the only time FolderTrace will ask.")
		r, _, _ := procMessageBoxW.Call(hwnd, uintptr(unsafe.Pointer(text)), uintptr(unsafe.Pointer(title)), 0x3|0x40|0x200)
		switch r {
		case 6:
			return reviewRate
		case 7:
			return reviewFeedback
		}
		return reviewNotNow
	}

	// TASKDIALOG_BUTTON and TASKDIALOGCONFIG are byte-packed, so they're laid out by hand.
	buttons := make([]byte, 12*len(ids))
	for i := range ids {
		binary.LittleEndian.PutUint32(buttons[i*12:], uint32(ids[i]))
		binary.LittleEndian.PutUint64(buttons[i*12+4:], uint64(uintptr(unsafe.Pointer(labels[i]))))
	}
	cfg := make([]byte, 160)
	put32 := func(off int, v uint32) { binary.LittleEndian.PutUint32(cfg[off:], v) }
	put64 := func(off int, v uintptr) { binary.LittleEndian.PutUint64(cfg[off:], uint64(v)) }
	put32(0, 160)                                   // cbSize
	put64(4, hwnd)                                  // hwndParent
	put32(20, 0x8|0x1000)                           // TDF_ALLOW_DIALOG_CANCELLATION | TDF_POSITION_RELATIVE_TO_WINDOW
	put64(28, uintptr(unsafe.Pointer(title)))       // pszWindowTitle
	put64(44, uintptr(unsafe.Pointer(main)))        // pszMainInstruction
	put64(52, uintptr(unsafe.Pointer(body)))        // pszContent
	put32(60, uint32(len(ids)))                     // cButtons
	put64(64, uintptr(unsafe.Pointer(&buttons[0]))) // pButtons
	put32(72, idNotNowBtn)                          // nDefaultButton
	var pressed int32
	r, _, _ := procTaskDialogIndirect.Call(uintptr(unsafe.Pointer(&cfg[0])), uintptr(unsafe.Pointer(&pressed)), 0, 0)
	if r != 0 { // the box couldn't be shown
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
