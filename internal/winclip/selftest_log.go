package winclip

import (
	"os"
	"path/filepath"

	"shuntie/internal/config"
)

// DefaultSelfTestLogPath is %AppData%\ShunTie\selftest.log, or the executable's
// directory if the AppData folder cannot be created.
func DefaultSelfTestLogPath() string {
	if dir, err := config.Dir(""); err == nil && dir != "" {
		if mkErr := os.MkdirAll(dir, 0o700); mkErr == nil {
			return filepath.Join(dir, "selftest.log")
		}
	}
	exe, err := os.Executable()
	if err != nil || exe == "" {
		return "selftest.log"
	}
	return filepath.Join(filepath.Dir(exe), "selftest.log")
}
