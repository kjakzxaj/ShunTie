package privacy

import (
	"encoding/binary"
	"path/filepath"
	"strings"
)

const (
	FormatExcludeMonitor = "ExcludeClipboardContentFromMonitorProcessing"
	FormatCanInclude     = "CanIncludeInClipboardHistory"
)

var passwordProcesses = map[string]struct{}{
	"1password.exe":                 {},
	"1password-browser-support.exe": {},
	"keepass.exe":                   {},
	"keepassxc.exe":                 {},
	"bitwarden.exe":                 {},
	"lastpass.exe":                  {},
	"dashlane.exe":                  {},
	"enpass.exe":                    {},
	"roboform.exe":                  {},
	"identity_helper.exe":           {},
	"keeperpasswordmanager.exe":     {},
	"keeper.exe":                    {},
	"nordpass.exe":                  {},
	"protonpass.exe":                {},
	"proton pass.exe":               {},
	"stickypassword.exe":            {},
	"passwordsafe.exe":              {},
	"pwsafe.exe":                    {},
	"safeincloud.exe":               {},
	"buttercup.exe":                 {},
	"credentialuibroker.exe":        {},
	"logonui.exe":                   {},
	"authy desktop.exe":             {},
}

var passwordTitleBits = []string{
	"1password",
	"bitwarden",
	"keepass",
	"lastpass",
	"dashlane",
	"nordpass",
	"enpass",
	"keeper password",
	"roboform",
	"proton pass",
	"sticky password",
	"password safe",
}

// HasAppExclusion reports official Windows clipboard-history opt-out formats.
func HasAppExclusion(formats map[string][]byte) bool {
	if _, ok := formats[FormatExcludeMonitor]; ok {
		return true
	}
	if v, ok := formats[FormatCanInclude]; ok {
		if len(v) >= 4 && binary.LittleEndian.Uint32(v[:4]) == 0 {
			return true
		}
		if len(v) == 1 && v[0] == 0 {
			return true
		}
	}
	return false
}

func IsPasswordManagerProcess(name string) bool {
	base := strings.ToLower(baseName(name))
	_, ok := passwordProcesses[base]
	return ok
}

func baseName(name string) string {
	name = strings.ReplaceAll(name, `\`, `/`)
	return filepath.Base(name)
}

func TitleLooksLikePasswordManager(title string) bool {
	t := strings.ToLower(strings.TrimSpace(title))
	if t == "" {
		return false
	}
	for _, bit := range passwordTitleBits {
		if strings.Contains(t, bit) {
			return true
		}
	}
	return false
}

// ShouldIgnore is the combined policy used when a new clipboard payload arrives.
// App-authored exclusion formats always win. Password heuristics apply only when
// ignorePassword is true.
func ShouldIgnore(formats map[string][]byte, ignorePassword, passwordField bool, process, title string) bool {
	if HasAppExclusion(formats) {
		return true
	}
	if !ignorePassword {
		return false
	}
	return passwordField || IsPasswordManagerProcess(process) || TitleLooksLikePasswordManager(title)
}
