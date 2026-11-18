package main

import "testing"

func TestRunHistoryParsing(t *testing.T) {
	if got := rot13(`P:\Tnzrf\Elhwvak\Elhwvak.rkr`); got != `C:\Games\Ryujinx\Ryujinx.exe` {
		t.Errorf("rot13 = %q", got)
	}
	env := func(k string) string {
		return map[string]string{"ProgramFiles": `C:\Program Files`, "ProgramFiles(x86)": `C:\Program Files (x86)`}[k]
	}
	for in, want := range map[string]string{
		`{6D809377-6AF0-444B-8957-A3773F02200E}\Jan\Jan.exe`:     `C:\Program Files\Jan\Jan.exe`,
		`{7C5A40EF-A0FB-4BFC-874A-C0F2E0B9FA8E}\Steam\steam.exe`: `C:\Program Files (x86)\Steam\steam.exe`,
		`{1AC14E77-02E7-4E5D-B744-2EB1AE5198B7}\notepad.exe`:     ``, // System32 says nothing about AppData
		`D:\Emulators\gopher64\gopher64.exe`:                     `D:\Emulators\gopher64\gopher64.exe`,
		`Microsoft.Windows.Explorer`:                             ``,
		`{0139D44E-6AFE-49F2-8690-3DAFCAE6FFB8}\Discord.lnk`:     ``,
		`UEME_CTLSESSION`: ``,
		`{F38BF404-1D43-42F2-9305-67DE0B28FC23}\explorer.exe`:      ``, // windir isn't set in this test
		`{AAAAAAAA-0000-0000-0000-000000000000}\Something\app.exe`: ``,
	} {
		if got := userAssistPath(in, env); got != want {
			t.Errorf("userAssistPath(%q) = %q, want %q", in, got, want)
		}
	}
	if compatStorePath(`C:\Users\x\AppData\Local\Jan\jan.exe`) == "" || compatStorePath(`SIGN.MEDIA=12345 setup.zip`) != "" {
		t.Error("compatStorePath")
	}
	merged := mergeRan([]ranProgram{{Path: `C:\A\a.exe`}}, []ranProgram{{Path: `c:\a\A.EXE`, Friendly: "Alpha"}, {Path: `C:\B\b.exe`}})
	if len(merged) != 2 || merged[0].Friendly != "Alpha" {
		t.Errorf("mergeRan = %+v", merged)
	}
}
