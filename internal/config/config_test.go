package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestApplyLoadedJSONDefaults(t *testing.T) {
	s, err := ApplyLoadedJSON([]byte(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	d := DefaultSettings()
	if s != d {
		t.Fatalf("got %+v want %+v", s, d)
	}
	if s.HistoryLimit != 1000 {
		t.Fatalf("default limit %d", s.HistoryLimit)
	}
}

func TestApplyLoadedJSONKeepsExplicit200(t *testing.T) {
	s, err := ApplyLoadedJSON([]byte(`{"historyLimit":200}`))
	if err != nil {
		t.Fatal(err)
	}
	if s.HistoryLimit != 200 {
		t.Fatalf("ApplyLoadedJSON should not migrate, got %d", s.HistoryLimit)
	}
}

func TestApplyLoadedJSONPartialAndClamp(t *testing.T) {
	s, err := ApplyLoadedJSON([]byte(`{"hotkey":"alt+shift+q","historyLimit":5,"autoStart":true,"ignorePassword":false}`))
	if err != nil {
		t.Fatal(err)
	}
	if s.Hotkey != "Shift+Alt+Q" {
		t.Fatalf("hotkey %q", s.Hotkey)
	}
	if s.HistoryLimit != MinLimit {
		t.Fatalf("limit %d", s.HistoryLimit)
	}
	if !s.AutoStart || s.IgnorePassword {
		t.Fatalf("%+v", s)
	}
}

func TestApplyLoadedJSONRejectsWinV(t *testing.T) {
	if _, err := ApplyLoadedJSON([]byte(`{"hotkey":"Win+V"}`)); err == nil {
		t.Fatal("expected error")
	}
}

func TestMigrateFromDiskLegacy200(t *testing.T) {
	in := Settings{Hotkey: "Ctrl+Shift+V", HistoryLimit: 200, IgnorePassword: true}
	out, changed := MigrateFromDisk(in, 0)
	if !changed || out.HistoryLimit != 1000 {
		t.Fatalf("got %+v changed=%v", out, changed)
	}
	// Already on current schema: keep an explicit 200.
	kept, changed := MigrateFromDisk(Settings{HistoryLimit: 200, SchemaVersion: SchemaVersion}, SchemaVersion)
	if changed || kept.HistoryLimit != 200 {
		t.Fatalf("should keep explicit 200, got %+v changed=%v", kept, changed)
	}
	other, changed := MigrateFromDisk(Settings{HistoryLimit: 500}, 0)
	if changed || other.HistoryLimit != 500 {
		t.Fatalf("non-legacy limit should stay, got %+v", other)
	}
}

func TestOpenMigratesLegacyDefault200(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "settings.json")
	legacy := "{\n  \"hotkey\": \"Ctrl+Shift+V\",\n  \"historyLimit\": 200,\n  \"autoStart\": false,\n  \"ignorePassword\": true\n}\n"
	if err := os.WriteFile(path, []byte(legacy), 0o600); err != nil {
		t.Fatal(err)
	}
	st, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	if st.Get().HistoryLimit != 1000 {
		t.Fatalf("migrated limit %d", st.Get().HistoryLimit)
	}
	if st.Get().SchemaVersion != SchemaVersion {
		t.Fatalf("schema %d", st.Get().SchemaVersion)
	}
	st2, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	if st2.Get().HistoryLimit != 1000 {
		t.Fatalf("persisted limit %d", st2.Get().HistoryLimit)
	}

	// After migration, an explicit save of 200 must stick.
	next := st2.Get()
	next.HistoryLimit = 200
	if err := st2.Update(next); err != nil {
		t.Fatal(err)
	}
	st3, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	if st3.Get().HistoryLimit != 200 {
		t.Fatalf("explicit 200 after migration got %d", st3.Get().HistoryLimit)
	}
}

func TestOpenAndUpdateRoundTrip(t *testing.T) {
	dir := t.TempDir()
	st, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	if st.Get() != DefaultSettings() {
		t.Fatalf("defaults %+v", st.Get())
	}
	if st.LogPath() != filepath.Join(dir, "shuntie.log") {
		t.Fatal(st.LogPath())
	}
	next := Settings{
		Hotkey:         "Ctrl+Alt+V",
		HistoryLimit:   500,
		AutoStart:      true,
		IgnorePassword: false,
	}
	if err := st.Update(next); err != nil {
		t.Fatal(err)
	}
	st2, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	want := next
	want.SchemaVersion = SchemaVersion
	if st2.Get() != want {
		t.Fatalf("got %+v want %+v", st2.Get(), want)
	}
	if st2.HistoryDB() != filepath.Join(dir, "history.db") {
		t.Fatal(st2.HistoryDB())
	}
}

func TestOpenMissingDir(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "nested", "app")
	st, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(dir); err != nil {
		t.Fatal(err)
	}
	_ = st
}

func TestClampLimit(t *testing.T) {
	if ClampLimit(1) != MinLimit || ClampLimit(99999) != MaxLimit || ClampLimit(123) != 123 || ClampLimit(1000) != 1000 {
		t.Fatal("clamp")
	}
}

func TestDefaultLimitIs1000(t *testing.T) {
	if DefaultLimit != 1000 || DefaultSettings().HistoryLimit != 1000 {
		t.Fatal(DefaultLimit)
	}
}
