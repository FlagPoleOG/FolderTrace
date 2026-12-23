package main

import (
	"os"
	"syscall"
)

func init() {
	makeSparse = func(path string) {
		f, err := os.OpenFile(path, os.O_WRONLY, 0)
		if err != nil {
			return
		}
		defer f.Close()
		const fsctlSetSparse = 0x900c4
		var returned uint32
		// Best effort. Truncate still sets and checks the same logical size.
		_ = syscall.DeviceIoControl(syscall.Handle(f.Fd()), fsctlSetSparse, nil, 0, nil, 0, &returned, nil)
	}
}
