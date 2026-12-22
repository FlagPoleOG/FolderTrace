package main

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf16"
)

// binRecord builds a Recycle Bin $I record the way Windows writes it.
func binRecord(version uint64, path string) []byte {
	b := binary.LittleEndian.AppendUint64(nil, version)
	b = binary.LittleEndian.AppendUint64(b, 4096)
	b = binary.LittleEndian.AppendUint64(b, 133_000_000_000_000_000)
	u := append(utf16.Encode([]rune(path)), 0)
	if version == 2 {
		b = binary.LittleEndian.AppendUint32(b, uint32(len(u)))
	} else {
		u = append(u, make([]uint16, 260-len(u))...)
	}
	for _, c := range u {
		b = binary.LittleEndian.AppendUint16(b, c)
	}
	return b
}

func TestBinRecordPath(t *testing.T) {
	const p = `C:\Users\Zoë\AppData\Local\Old App`
	for _, v := range []uint64{1, 2} {
		if got := binRecordPath(binRecord(v, p)); got != p {
			t.Errorf("version %d: got %q", v, got)
		}
	}
	whole := binRecord(2, p)
	for _, bad := range [][]byte{nil, whole[:10], whole[:26], whole[:40], binRecord(3, p)} {
		if got := binRecordPath(bad); got != "" {
			t.Errorf("broken record read as %q", got)
		}
	}
}

func TestNewInBin(t *testing.T) {
	dir := t.TempDir()
	bin := filepath.Join(dir, "bin")
	bins := []string{bin, filepath.Join(dir, "no bin on this drive")}
	put := func(name string, data []byte) {
		t.Helper()
		if err := os.MkdirAll(bin, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(bin, name), data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	check := func(when string, before map[string]bool, wantFound, wantOK bool) {
		t.Helper()
		if found, ok := newInBin(bins, before, "Old App"); found != wantFound || ok != wantOK {
			t.Errorf("%s: found %v ok %v, want %v %v", when, found, ok, wantFound, wantOK)
		}
	}
	check("no bin yet", nil, false, true)

	// A folder with the same name was recycled last week. That says nothing about today.
	put("$IAAAAAA", binRecord(2, `C:\Users\Me\AppData\Local\Old App`))
	before, ok := binRecords(bins)
	if !ok || len(before) != 1 {
		t.Fatalf("records %v ok %v", before, ok)
	}
	check("only an old record", before, false, true)

	put("$IBBBBBB", binRecord(2, `C:\Users\Me\AppData\Local\Another App`))
	put("$RCCCCCC", binRecord(2, `C:\Users\Me\AppData\Local\Old App`)) // contents, not a record
	check("something else recycled", before, false, true)

	put("$IDDDDDD", binRecord(2, `D:\MOVED~1\Local\OLD APP`))
	check("recycled", before, true, true)

	// A bin that's there but can't be listed isn't proof of anything.
	if _, ok := binRecords([]string{"no folder can be called this\x00"}); ok {
		t.Error("an unreadable bin counted as read")
	}
}

func TestCleanupMessage(t *testing.T) {
	for _, c := range []struct {
		name    string
		in      cleanup
		want    string
		problem bool
	}{
		{"recycled", cleanup{moved: 1, movedBytes: 2 << 20}, "Moved 1 folder (" + FormatSize(2<<20) + ") to the Recycle Bin.", false},
		{"deleted for good", cleanup{forGood: []string{`Local\Old App`}},
			`Windows deleted Local\Old App for good. It isn't in your Recycle Bin, so you can't put it back.`, true},
		{"two for good", cleanup{forGood: []string{"A", "B"}},
			"Windows deleted 2 for good: A, B. They aren't in your Recycle Bin, so you can't put them back.", true},
		{"some of each", cleanup{moved: 2, forGood: []string{"A"}},
			"Moved 2 folders (" + FormatSize(0) + ") to the Recycle Bin. Windows deleted A for good. It isn't in your Recycle Bin, so you can't put it back.", true},
		{"can't tell", cleanup{unsure: []string{"A"}},
			"Removed, but FolderTrace couldn't check whether the Recycle Bin has it: A.", true},
		{"already gone", cleanup{missing: []string{"A"}}, "Already gone before FolderTrace got to it: A.", true},
		{"stopped", cleanup{canceled: true}, "Moved 0 folders (" + FormatSize(0) + ") to the Recycle Bin. You stopped it, so the rest were left alone.", true},
	} {
		got, problem := c.in.message()
		if got != c.want || problem != c.problem {
			t.Errorf("%s: %q %v", c.name, got, problem)
		}
		if len(c.in.forGood) > 0 && c.in.moved == 0 && strings.Contains(got, "Moved") {
			t.Errorf("%s says something moved to the Recycle Bin", c.name)
		}
	}
}
