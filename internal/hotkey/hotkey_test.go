package hotkey

import "testing"

func TestParseNormalize(t *testing.T) {
	c, err := Parse("ctrl+shift+v")
	if err != nil {
		t.Fatal(err)
	}
	if c.String() != "Ctrl+Shift+V" {
		t.Fatalf("got %q", c.String())
	}
	if c.VK() != 0x56 {
		t.Fatalf("vk=%#x", c.VK())
	}
	if c.Modifiers()&0x0002 == 0 || c.Modifiers()&0x0004 == 0 || c.Modifiers()&0x4000 == 0 {
		t.Fatalf("modifiers=%#x", c.Modifiers())
	}
}

func TestParseRejectsWinV(t *testing.T) {
	if _, err := Parse("Win+V"); err == nil {
		t.Fatal("expected error for Win+V")
	}
	if _, err := Parse("windows-v"); err == nil {
		t.Fatal("expected error for windows-v")
	}
}

func TestParseRejectsNoModifier(t *testing.T) {
	if _, err := Parse("V"); err == nil {
		t.Fatal("expected error")
	}
}

func TestParseFunctionKeys(t *testing.T) {
	c, err := Parse("Ctrl+Alt+F12")
	if err != nil {
		t.Fatal(err)
	}
	if c.String() != "Ctrl+Alt+F12" || c.VK() != 0x7B {
		t.Fatalf("%s vk=%#x", c.String(), c.VK())
	}
}

func TestFromVKRoundTrip(t *testing.T) {
	orig, err := Parse("Alt+Shift+Space")
	if err != nil {
		t.Fatal(err)
	}
	got, err := FromVK(orig.Modifiers(), orig.VK())
	if err != nil {
		t.Fatal(err)
	}
	if got.String() != orig.String() {
		t.Fatalf("got %q want %q", got.String(), orig.String())
	}
}

func TestReserved(t *testing.T) {
	c := Combo{Win: true, Key: "V"}
	if !c.IsReserved() {
		t.Fatal("Win+V should be reserved")
	}
	c.Ctrl = true
	if c.IsReserved() {
		t.Fatal("Win+Ctrl+V is not the system shortcut")
	}
}

func TestDefaultParses(t *testing.T) {
	c, err := Parse(Default)
	if err != nil {
		t.Fatal(err)
	}
	if c.String() != Default {
		t.Fatalf("got %q", c.String())
	}
}
