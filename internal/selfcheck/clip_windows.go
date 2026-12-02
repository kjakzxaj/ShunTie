//go:build windows

package selfcheck

import "shuntie/internal/winclip"

func init() {
	clipboardProbe = winclip.Probe
}
