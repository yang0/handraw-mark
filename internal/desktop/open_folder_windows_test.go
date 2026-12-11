//go:build windows

package desktop

import "testing"

func TestBuildWindowsExplorerCmdLine(t *testing.T) {
	fileCmd := buildWindowsExplorerCmdLine(`C:/Users/yang0/My Project/exports/GIF 01-55-12.gif`, false)
	wantFile := `explorer.exe /select,"C:\Users\yang0\My Project\exports\GIF 01-55-12.gif"`
	if fileCmd != wantFile {
		t.Fatalf("file cmd = %q, want %q", fileCmd, wantFile)
	}

	dirCmd := buildWindowsExplorerCmdLine(`C:/Users/yang0/My Project/exports`, true)
	wantDir := `explorer.exe "C:\Users\yang0\My Project\exports"`
	if dirCmd != wantDir {
		t.Fatalf("dir cmd = %q, want %q", dirCmd, wantDir)
	}
}
