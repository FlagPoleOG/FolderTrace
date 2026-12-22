package main

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf16"
)

// Windows can offer to delete a folder for good when the Recycle Bin can't take it, and
// it reports that the same way as a normal move. So FolderTrace looks in the Recycle Bin
// afterward. It only reads the bin's records here and never changes them.

// binRecordPath reads where an item was before it was deleted, from one of the Recycle
// Bin's $I records. It returns "" for anything that isn't one.
func binRecordPath(data []byte) string {
	const head = 24 // version, size and time, 8 bytes each
	if len(data) < head {
		return ""
	}
	var name []byte
	switch binary.LittleEndian.Uint64(data) {
	case 1: // Windows 8.1 and older: a fixed 260 characters
		name = data[head:]
	case 2: // Windows 10 and 11: a length, then the path
		if len(data) < head+4 {
			return ""
		}
		n := uint64(binary.LittleEndian.Uint32(data[head:])) * 2
		name = data[head+4:]
		if n > uint64(len(name)) {
			return ""
		}
		name = name[:n]
	default:
		return ""
	}
	var u []uint16
	for i := 0; i+1 < len(name); i += 2 {
		c := binary.LittleEndian.Uint16(name[i:])
		if c == 0 {
			break
		}
		u = append(u, c)
	}
	return string(utf16.Decode(u))
}

// binRecords lists the $I records in the given Recycle Bin folders. A folder that isn't
// there is an empty bin. ok is false if a folder is there but can't be read.
func binRecords(bins []string) (records map[string]bool, ok bool) {
	records, ok = map[string]bool{}, true
	for _, bin := range bins {
		entries, err := os.ReadDir(bin)
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			ok = false
		}
		for _, e := range entries {
			if strings.HasPrefix(strings.ToUpper(e.Name()), "$I") {
				records[filepath.Join(bin, e.Name())] = true
			}
		}
	}
	return records, ok
}

// newInBin reports whether the bins hold a record for a folder called name that wasn't
// there before. It goes by the name, since Windows can write the rest of the path
// another way (short names, or an AppData folder that was moved to another drive).
// ok is false if it isn't there but something couldn't be read.
func newInBin(bins []string, before map[string]bool, name string) (found, ok bool) {
	records, ok := binRecords(bins)
	for r := range records {
		if before[r] {
			continue
		}
		data, err := os.ReadFile(r)
		if err != nil {
			ok = false
			continue
		}
		p := binRecordPath(data)
		if strings.EqualFold(p[strings.LastIndexAny(p, `\/`)+1:], name) {
			return true, true
		}
	}
	return false, ok
}

// cleanup is what happened to the folders a person chose to delete.
type cleanup struct {
	moved      int // seen in the Recycle Bin
	movedBytes int64
	cacheBytes int64 // the part of movedBytes that was cache
	forGood    []string
	unsure     []string // gone, but the Recycle Bin couldn't be read
	missing    []string // already gone before FolderTrace did anything
	canceled   bool
	refused    []string
	failed     []string
}

// message says what happened. problem is true when there's more to it than folders
// moving to the Recycle Bin.
func (c cleanup) message() (msg string, problem bool) {
	var parts []string
	if c.moved > 0 || len(c.forGood)+len(c.unsure)+len(c.missing) == 0 {
		noun := "folders"
		if c.moved == 1 {
			noun = "folder"
		}
		parts = append(parts, fmt.Sprintf("Moved %d %s (%s) to the Recycle Bin.", c.moved, noun, FormatSize(c.movedBytes)))
		if note := CacheNote(c.movedBytes, c.cacheBytes); note != "" {
			parts = append(parts, note)
		}
	}
	clean := len(parts)
	if n := len(c.forGood); n == 1 {
		parts = append(parts, "Windows deleted "+c.forGood[0]+" for good. It isn't in your Recycle Bin, so you can't put it back.")
	} else if n > 1 {
		parts = append(parts, fmt.Sprintf("Windows deleted %d for good: %s. They aren't in your Recycle Bin, so you can't put them back.", n, strings.Join(c.forGood, ", ")))
	}
	if len(c.unsure) > 0 {
		parts = append(parts, "Removed, but FolderTrace couldn't check whether the Recycle Bin has it: "+strings.Join(c.unsure, ", ")+".")
	}
	if len(c.missing) > 0 {
		parts = append(parts, "Already gone before FolderTrace got to it: "+strings.Join(c.missing, ", ")+".")
	}
	if c.canceled {
		parts = append(parts, "You stopped it, so the rest were left alone.")
	}
	if len(c.refused) > 0 {
		parts = append(parts, "Left alone because they can't go to the Recycle Bin, and FolderTrace never deletes permanently: "+strings.Join(c.refused, ", ")+".")
	}
	if len(c.failed) > 0 {
		parts = append(parts, fmt.Sprintf("%d couldn't be removed, maybe because a program is using them: %s.", len(c.failed), strings.Join(c.failed, ", ")))
	}
	return strings.Join(parts, " "), len(parts) > clean
}
