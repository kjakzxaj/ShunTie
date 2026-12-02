package privacy

import (
	"encoding/binary"
	"testing"
)

func TestHasAppExclusion(t *testing.T) {
	if !HasAppExclusion(map[string][]byte{FormatExcludeMonitor: {1}}) {
		t.Fatal("exclude format")
	}
	zero := make([]byte, 4)
	if !HasAppExclusion(map[string][]byte{FormatCanInclude: zero}) {
		t.Fatal("dword 0")
	}
	one := make([]byte, 4)
	binary.LittleEndian.PutUint32(one, 1)
	if HasAppExclusion(map[string][]byte{FormatCanInclude: one}) {
		t.Fatal("dword 1 should be allowed")
	}
	if HasAppExclusion(nil) {
		t.Fatal("empty")
	}
}

func TestProcessAndTitle(t *testing.T) {
	if !IsPasswordManagerProcess(`C:\Program Files\Bitwarden\bitwarden.exe`) {
		t.Fatal("process")
	}
	if IsPasswordManagerProcess("notepad.exe") {
		t.Fatal("notepad")
	}
	if !TitleLooksLikePasswordManager("Bitwarden") {
		t.Fatal("title")
	}
	if TitleLooksLikePasswordManager("Notes") {
		t.Fatal("notes")
	}
}

func TestShouldIgnorePolicy(t *testing.T) {
	if !ShouldIgnore(map[string][]byte{FormatExcludeMonitor: {}}, false, false, "notepad.exe", "x") {
		t.Fatal("exclusion always applies")
	}
	if ShouldIgnore(nil, false, true, "bitwarden.exe", "Bitwarden") {
		t.Fatal("heuristics off")
	}
	if !ShouldIgnore(nil, true, true, "notepad.exe", "Doc") {
		t.Fatal("password field")
	}
	if !ShouldIgnore(nil, true, false, "KeePassXC.exe", "") {
		t.Fatal("process heuristic")
	}
	if ShouldIgnore(nil, true, false, "chrome.exe", "Gmail") {
		t.Fatal("normal")
	}
}
