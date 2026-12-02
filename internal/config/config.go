package config

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"shuntie/internal/hotkey"
)

const (
	AppName            = "瞬贴"
	AppDirName         = "ShunTie"
	DefaultLimit       = 1000
	LegacyDefaultLimit = 200
	MinLimit           = 20
	MaxLimit           = 2000
	SchemaVersion      = 2
)

// Settings is persisted as settings.json in the app data directory.
type Settings struct {
	Hotkey         string `json:"hotkey"`
	HistoryLimit   int    `json:"historyLimit"`
	AutoStart      bool   `json:"autoStart"`
	IgnorePassword bool   `json:"ignorePassword"`
	SchemaVersion  int    `json:"schemaVersion,omitempty"`
}

type Store struct {
	dir  string
	path string
	cur  Settings
}

func DefaultSettings() Settings {
	return Settings{
		Hotkey:         hotkey.Default,
		HistoryLimit:   DefaultLimit,
		AutoStart:      false,
		IgnorePassword: true,
		SchemaVersion:  SchemaVersion,
	}
}

// Dir returns %AppData%/ShunTie or an override.
func Dir(override string) (string, error) {
	if override != "" {
		return override, nil
	}
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, AppDirName), nil
}

func Open(overrideDir string) (*Store, error) {
	dir, err := Dir(overrideDir)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	s := &Store{
		dir:  dir,
		path: filepath.Join(dir, "settings.json"),
		cur:  DefaultSettings(),
	}
	if err := s.load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	return s, nil
}

func (s *Store) Dir() string   { return s.dir }
func (s *Store) Path() string  { return s.path }
func (s *Store) Get() Settings { return s.cur }
func (s *Store) HistoryDB() string {
	return filepath.Join(s.dir, "history.db")
}
func (s *Store) WebViewDir() string {
	return filepath.Join(s.dir, "webview")
}

func (s *Store) LogPath() string {
	return filepath.Join(s.dir, "shuntie.log")
}

// LogPathIn returns the log file path under the app data directory.
func LogPathIn(dir string) string {
	return filepath.Join(dir, "shuntie.log")
}

func (s *Store) Update(next Settings) error {
	next.SchemaVersion = SchemaVersion
	b, err := json.Marshal(next)
	if err != nil {
		return err
	}
	cleaned, err := ApplyLoadedJSON(b)
	if err != nil {
		return err
	}
	cleaned.SchemaVersion = SchemaVersion
	if err := atomicWriteJSON(s.path, cleaned); err != nil {
		return err
	}
	s.cur = cleaned
	return nil
}

func (s *Store) load() error {
	b, err := os.ReadFile(s.path)
	if err != nil {
		return err
	}
	cleaned, schema, err := applyLoadedJSONWithSchema(b)
	if err != nil {
		return err
	}
	cleaned, migrated := MigrateFromDisk(cleaned, schema)
	if cleaned.SchemaVersion != SchemaVersion {
		cleaned.SchemaVersion = SchemaVersion
		migrated = true
	}
	s.cur = cleaned
	if migrated {
		if err := atomicWriteJSON(s.path, cleaned); err != nil {
			// Keep the in-memory migrated settings even if persist fails.
			return nil
		}
	}
	return nil
}

// MigrateFromDisk upgrades settings saved by older versions.
// Files that still use the previous default of 200 are moved to 1000;
// an explicit later choice of 200 is kept once schemaVersion is current.
func MigrateFromDisk(s Settings, schemaVersion int) (Settings, bool) {
	if schemaVersion < 2 && s.HistoryLimit == LegacyDefaultLimit {
		s.HistoryLimit = DefaultLimit
		s.SchemaVersion = SchemaVersion
		return s, true
	}
	return s, false
}

// ApplyLoadedJSON applies defaults for omitted fields and validates values.
// It does not migrate legacy defaults; use Open or MigrateFromDisk for that.
func ApplyLoadedJSON(b []byte) (Settings, error) {
	s, _, err := applyLoadedJSONWithSchema(b)
	return s, err
}

func applyLoadedJSONWithSchema(b []byte) (Settings, int, error) {
	raw := map[string]json.RawMessage{}
	if err := json.Unmarshal(b, &raw); err != nil {
		return Settings{}, 0, err
	}
	out := DefaultSettings()
	schema := 0
	if v, ok := raw["schemaVersion"]; ok {
		if err := json.Unmarshal(v, &schema); err != nil {
			return Settings{}, 0, err
		}
		if schema > 0 {
			out.SchemaVersion = schema
		}
	}
	if v, ok := raw["hotkey"]; ok {
		var s string
		if err := json.Unmarshal(v, &s); err != nil {
			return Settings{}, 0, err
		}
		if s == "" {
			out.Hotkey = hotkey.Default
		} else {
			c, err := hotkey.Parse(s)
			if err != nil {
				return Settings{}, 0, err
			}
			out.Hotkey = c.String()
		}
	}
	if v, ok := raw["historyLimit"]; ok {
		var n int
		if err := json.Unmarshal(v, &n); err != nil {
			return Settings{}, 0, err
		}
		out.HistoryLimit = ClampLimit(n)
	}
	if v, ok := raw["autoStart"]; ok {
		if err := json.Unmarshal(v, &out.AutoStart); err != nil {
			return Settings{}, 0, err
		}
	}
	if v, ok := raw["ignorePassword"]; ok {
		if err := json.Unmarshal(v, &out.IgnorePassword); err != nil {
			return Settings{}, 0, err
		}
	}
	return out, schema, nil
}

func ClampLimit(n int) int {
	if n < MinLimit {
		return MinLimit
	}
	if n > MaxLimit {
		return MaxLimit
	}
	return n
}

func atomicWriteJSON(path string, v any) error {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	b = append(b, '\n')
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
