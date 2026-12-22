//go:build windows

package main

import (
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

// This is the only place FolderTrace removes anything, and only folders the person
// checked and confirmed. They go to the Recycle Bin, so they can be restored.
// If a folder can't go to the Recycle Bin, FolderTrace leaves it alone instead.

var (
	procSHFileOperationW                 = shell32.NewProc("SHFileOperationW")
	procGetVolumeNameForVolumeMountPoint = kernel32.NewProc("GetVolumeNameForVolumeMountPointW")
)

type shFileOp struct {
	hwnd          uintptr
	wFunc         uint32
	pFrom         *uint16
	pTo           *uint16
	fFlags        uint16
	fAnyAborted   int32
	hNameMappings uintptr
	progressTitle *uint16
}

const _ = uint(56 - unsafe.Sizeof(shFileOp{}))
const _ = uint(unsafe.Sizeof(shFileOp{}) - 56)

const (
	foDelete       = 3
	fofAllowUndo   = 0x40 // Recycle Bin, never a permanent delete
	fofNoConfirm   = 0x10 // FolderTrace already asked
	fofWantNukeWar = 0x4000
	driveFixed     = 3
)

type recycleResult int

const (
	recycled recycleResult = iota
	recycleFailed
	recycleCanceled
	recycleRefused // the Recycle Bin can't take it, so it was left alone
	recycleForGood // Windows deleted it, and it isn't in the Recycle Bin
	recycleUnsure  // it's gone, but the Recycle Bin couldn't be read
	recycleMissing // it was gone before FolderTrace did anything
)

// recycleBinRefusal says why a folder can't go to the Recycle Bin, or "" if it can.
// Windows would otherwise delete it permanently, and FolderTrace never does that.
func recycleBinRefusal(path string, size int64) string {
	vol := filepath.VolumeName(path)
	if len(vol) != 2 || vol[1] != ':' {
		return "it isn't on a drive with a Recycle Bin"
	}
	root := vol + `\`
	r, _, _ := procGetDriveTypeW.Call(uintptr(unsafe.Pointer(wstr(root))))
	if r != driveFixed {
		return "its drive has no Recycle Bin"
	}
	for _, hive := range []syscall.Handle{syscall.HKEY_CURRENT_USER, syscall.HKEY_LOCAL_MACHINE} {
		if k, ok := openKey(hive, `Software\Microsoft\Windows\CurrentVersion\Policies\Explorer`, 0); ok {
			v, has := regDWORD(k, "NoRecycleFiles")
			syscall.RegCloseKey(k)
			if has && v != 0 {
				return "the Recycle Bin is turned off on this PC"
			}
		}
	}
	base := `Software\Microsoft\Windows\CurrentVersion\Explorer\BitBucket`
	if k, ok := openKey(syscall.HKEY_CURRENT_USER, base, 0); ok {
		v, has := regDWORD(k, "NukeOnDelete")
		syscall.RegCloseKey(k)
		if has && v != 0 {
			return "the Recycle Bin is set to delete files right away"
		}
	}
	buf := make([]uint16, 64)
	if r, _, _ := procGetVolumeNameForVolumeMountPoint.Call(uintptr(unsafe.Pointer(wstr(root))), uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf))); r != 0 {
		name := syscall.UTF16ToString(buf) // \\?\Volume{GUID}\
		if i, j := strings.Index(name, "{"), strings.Index(name, "}"); i >= 0 && j > i {
			if k, ok := openKey(syscall.HKEY_CURRENT_USER, base+`\Volume\`+name[i:j+1], 0); ok {
				nuke, hasNuke := regDWORD(k, "NukeOnDelete")
				maxMB, hasMax := regDWORD(k, "MaxCapacity")
				syscall.RegCloseKey(k)
				if hasNuke && nuke != 0 {
					return "the Recycle Bin on " + vol + " is set to delete files right away"
				}
				if hasMax && size > int64(maxMB)<<20 {
					return "it's bigger than the Recycle Bin on " + vol + " can hold"
				}
			}
		}
	}
	return ""
}

func regDWORD(k syscall.Handle, name string) (uint32, bool) {
	n, err := syscall.UTF16PtrFromString(name)
	if err != nil {
		return 0, false
	}
	var v, typ uint32
	size := uint32(4)
	if syscall.RegQueryValueEx(k, n, nil, &typ, (*byte)(unsafe.Pointer(&v)), &size) != nil || typ != syscall.REG_DWORD {
		return 0, false
	}
	return v, true
}

// recycle moves one folder to the Recycle Bin. Windows shows its own progress, and asks
// for administrator permission itself when a folder needs it. If Windows still finds it
// can't recycle something, it asks before deleting it for good, so nothing is lost
// without a second yes. The result says which of the two happened.
func recycle(hwnd uintptr, path string, size int64) (recycleResult, string) {
	if _, err := os.Lstat(path); os.IsNotExist(err) {
		return recycleMissing, ""
	}
	if why := recycleBinRefusal(path, size); why != "" {
		return recycleRefused, why
	}
	from, err := syscall.UTF16FromString(path)
	if err != nil {
		return recycleFailed, ""
	}
	from = append(from, 0) // the list ends with two zeros
	op := shFileOp{hwnd: hwnd, wFunc: foDelete, pFrom: &from[0], fFlags: fofAllowUndo | fofNoConfirm | fofWantNukeWar}
	bins := recycleBins()
	before, readable := binRecords(bins)
	ret, _, _ := procSHFileOperationW.Call(uintptr(unsafe.Pointer(&op)))
	if waitUntilGone(path, ret == 0 && op.fAnyAborted == 0) {
		return whereItWent(bins, before, readable, filepath.Base(path)), ""
	}
	switch {
	case op.fAnyAborted != 0:
		return recycleCanceled, ""
	case ret != 0:
		return recycleFailed, ""
	}
	return recycleFailed, "" // Windows said yes but the folder is still there
}

// recycleBins returns this person's Recycle Bin folder on every fixed drive, or none if
// Windows won't say who they are.
func recycleBins() []string {
	token, err := syscall.OpenCurrentProcessToken()
	if err != nil {
		return nil
	}
	defer token.Close()
	user, err := token.GetTokenUser()
	if err != nil {
		return nil
	}
	sid, err := user.User.Sid.String()
	if err != nil {
		return nil
	}
	var bins []string
	mask, _, _ := procGetLogicalDrives.Call()
	for i := 0; i < 26; i++ {
		if mask&(1<<i) == 0 {
			continue
		}
		root := string(rune('A'+i)) + `:\`
		if t, _, _ := procGetDriveTypeW.Call(uintptr(unsafe.Pointer(wstr(root)))); t == driveFixed {
			bins = append(bins, root+`$Recycle.Bin\`+sid)
		}
	}
	return bins
}

// whereItWent looks for a folder that's gone in the Recycle Bin. It retries briefly in
// case Windows is still writing the record.
func whereItWent(bins []string, before map[string]bool, readable bool, name string) recycleResult {
	ok := false
	for try := 0; try < 20; try++ {
		if try > 0 {
			time.Sleep(25 * time.Millisecond)
		}
		var found bool
		if found, ok = newInBin(bins, before, name); found {
			return recycled
		}
	}
	if len(bins) == 0 || !readable || !ok {
		return recycleUnsure
	}
	return recycleForGood
}

// waitUntilGone checks whether path no longer exists on disk. When Windows reports
// success, it retries briefly in case a pending delete or shell handle finishes
// clearing moments after SHFileOperationW returns.
func waitUntilGone(path string, allowRetry bool) bool {
	_, err := os.Lstat(path)
	if os.IsNotExist(err) {
		return true
	}
	if !allowRetry {
		return false
	}
	for range 20 {
		time.Sleep(25 * time.Millisecond)
		if _, err := os.Lstat(path); os.IsNotExist(err) {
			return true
		}
	}
	return false
}
