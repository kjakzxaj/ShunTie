//go:build windows

package host

import (
	"os"
	"strings"

	"golang.org/x/sys/windows/registry"
)

const autoStartValue = "ShunTie"
const autoStartFlag = "--autostart"

func exePath() (string, error) {
	return os.Executable()
}

func launchedAsAutoStart() bool {
	for _, a := range os.Args[1:] {
		if a == autoStartFlag {
			return true
		}
	}
	return false
}

func setAutoStart(enabled bool) error {
	k, err := registry.OpenKey(registry.CURRENT_USER, `Software\Microsoft\Windows\CurrentVersion\Run`, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer k.Close()
	if !enabled {
		err := k.DeleteValue(autoStartValue)
		if err == registry.ErrNotExist {
			return nil
		}
		return err
	}
	p, err := exePath()
	if err != nil {
		return err
	}
	return k.SetStringValue(autoStartValue, `"`+p+`" `+autoStartFlag)
}

func isAutoStartEnabled() bool {
	k, err := registry.OpenKey(registry.CURRENT_USER, `Software\Microsoft\Windows\CurrentVersion\Run`, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	defer k.Close()
	v, _, err := k.GetStringValue(autoStartValue)
	if err != nil {
		return false
	}
	p, err := exePath()
	if err != nil {
		return strings.TrimSpace(v) != ""
	}
	return strings.EqualFold(runValueExe(v), p)
}

func runValueExe(v string) string {
	v = strings.TrimSpace(v)
	if strings.HasPrefix(v, `"`) {
		if i := strings.Index(v[1:], `"`); i >= 0 {
			return v[1 : 1+i]
		}
	}
	if i := strings.Index(v, " --"); i >= 0 {
		return v[:i]
	}
	fields := strings.Fields(v)
	if len(fields) == 0 {
		return v
	}
	return fields[0]
}
