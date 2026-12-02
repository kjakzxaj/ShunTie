package hotkey

import (
	"fmt"
	"strconv"
	"strings"
	"unicode"
)

// Combo is a keyboard shortcut such as Ctrl+Shift+V.
type Combo struct {
	Ctrl  bool
	Shift bool
	Alt   bool
	Win   bool
	Key   string // canonical token, e.g. "V", "F12", "Space"
}

const Default = "Ctrl+Shift+V"

// Parse accepts forms like "ctrl+shift+v" or "Ctrl+Shift+V".
func Parse(s string) (Combo, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return Combo{}, fmt.Errorf("快捷键不能为空")
	}
	parts := strings.FieldsFunc(s, func(r rune) bool {
		return r == '+' || r == '-'
	})
	if len(parts) == 0 {
		return Combo{}, fmt.Errorf("无法识别快捷键")
	}
	var c Combo
	var key string
	for i, p := range parts {
		tok := normalizeToken(p)
		if tok == "" {
			return Combo{}, fmt.Errorf("无法识别快捷键")
		}
		switch tok {
		case "Ctrl":
			c.Ctrl = true
		case "Shift":
			c.Shift = true
		case "Alt":
			c.Alt = true
		case "Win":
			c.Win = true
		default:
			if i != len(parts)-1 || key != "" {
				return Combo{}, fmt.Errorf("无法识别按键 %q", p)
			}
			key = tok
		}
	}
	if key == "" {
		return Combo{}, fmt.Errorf("快捷键需要包含一个主键")
	}
	if !c.Ctrl && !c.Shift && !c.Alt && !c.Win {
		return Combo{}, fmt.Errorf("快捷键至少需要一个修饰键（Ctrl、Shift、Alt 或 Win）")
	}
	if !validKey(key) {
		return Combo{}, fmt.Errorf("不支持的主键 %q", key)
	}
	c.Key = key
	if c.IsReserved() {
		return Combo{}, fmt.Errorf("不能占用系统剪贴板快捷键 Win+V")
	}
	return c, nil
}

// IsReserved reports Win+V, which the system already uses for clipboard history.
func (c Combo) IsReserved() bool {
	return c.Win && !c.Ctrl && !c.Alt && !c.Shift && c.Key == "V"
}

func (c Combo) String() string {
	var b strings.Builder
	if c.Ctrl {
		b.WriteString("Ctrl+")
	}
	if c.Shift {
		b.WriteString("Shift+")
	}
	if c.Alt {
		b.WriteString("Alt+")
	}
	if c.Win {
		b.WriteString("Win+")
	}
	b.WriteString(c.Key)
	return b.String()
}

func (c Combo) Empty() bool {
	return c.Key == ""
}

// Modifiers returns the Windows MOD_* bits, including MOD_NOREPEAT.
func (c Combo) Modifiers() uint32 {
	var m uint32
	if c.Ctrl {
		m |= 0x0002 // MOD_CONTROL
	}
	if c.Shift {
		m |= 0x0004 // MOD_SHIFT
	}
	if c.Alt {
		m |= 0x0001 // MOD_ALT
	}
	if c.Win {
		m |= 0x0008 // MOD_WIN
	}
	m |= 0x4000 // MOD_NOREPEAT
	return m
}

// VK returns the Windows virtual-key code, or 0 if unknown.
func (c Combo) VK() uint32 {
	return virtualKey(c.Key)
}

func normalizeToken(p string) string {
	p = strings.TrimSpace(p)
	if p == "" {
		return ""
	}
	switch strings.ToLower(p) {
	case "ctrl", "control", "ctl":
		return "Ctrl"
	case "shift":
		return "Shift"
	case "alt", "option", "opt", "menu":
		return "Alt"
	case "win", "windows", "meta", "cmd", "command", "super":
		return "Win"
	case "esc", "escape":
		return "Esc"
	case "enter", "return":
		return "Enter"
	case "space", "spacebar":
		return "Space"
	case "tab":
		return "Tab"
	case "backspace", "bksp":
		return "Backspace"
	case "del", "delete":
		return "Delete"
	case "ins", "insert":
		return "Insert"
	case "home":
		return "Home"
	case "end":
		return "End"
	case "pgup", "pageup", "prior":
		return "PageUp"
	case "pgdn", "pagedown", "next":
		return "PageDown"
	case "left", "arrowleft":
		return "Left"
	case "right", "arrowright":
		return "Right"
	case "up", "arrowup":
		return "Up"
	case "down", "arrowdown":
		return "Down"
	case "plus", "=":
		return "Plus"
	case "minus", "_":
		return "Minus"
	case "comma", ",":
		return "Comma"
	case "period", ".", "dot":
		return "Period"
	case "slash", "/":
		return "Slash"
	case "backslash", "\\":
		return "Backslash"
	case "semicolon", ";":
		return "Semicolon"
	case "quote", "'":
		return "Quote"
	case "bracketleft", "[":
		return "LeftBracket"
	case "bracketright", "]":
		return "RightBracket"
	case "grave", "`", "backtick":
		return "Grave"
	}
	if len(p) >= 2 {
		up := strings.ToUpper(p)
		if up[0] == 'F' {
			n, err := strconv.Atoi(up[1:])
			if err == nil && n >= 1 && n <= 24 {
				return "F" + strconv.Itoa(n)
			}
		}
	}
	runes := []rune(p)
	if len(runes) == 1 {
		r := unicode.ToUpper(runes[0])
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return string(r)
		}
	}
	return ""
}

func validKey(key string) bool {
	return virtualKey(key) != 0
}

func virtualKey(key string) uint32 {
	if len(key) == 1 {
		r := rune(key[0])
		if r >= 'A' && r <= 'Z' {
			return uint32(r)
		}
		if r >= '0' && r <= '9' {
			return uint32(r)
		}
	}
	if strings.HasPrefix(key, "F") {
		n, err := strconv.Atoi(key[1:])
		if err == nil && n >= 1 && n <= 24 {
			return uint32(0x70 + n - 1)
		}
	}
	switch key {
	case "Space":
		return 0x20
	case "Tab":
		return 0x09
	case "Enter":
		return 0x0D
	case "Esc":
		return 0x1B
	case "Backspace":
		return 0x08
	case "Delete":
		return 0x2E
	case "Insert":
		return 0x2D
	case "Home":
		return 0x24
	case "End":
		return 0x23
	case "PageUp":
		return 0x21
	case "PageDown":
		return 0x22
	case "Left":
		return 0x25
	case "Up":
		return 0x26
	case "Right":
		return 0x27
	case "Down":
		return 0x28
	case "Plus":
		return 0xBB // VK_OEM_PLUS
	case "Minus":
		return 0xBD
	case "Comma":
		return 0xBC
	case "Period":
		return 0xBE
	case "Slash":
		return 0xBF
	case "Backslash":
		return 0xDC
	case "Semicolon":
		return 0xBA
	case "Quote":
		return 0xDE
	case "LeftBracket":
		return 0xDB
	case "RightBracket":
		return 0xDD
	case "Grave":
		return 0xC0
	}
	return 0
}

// FromVK builds a Combo from Windows modifier flags (without MOD_NOREPEAT) and a VK code.
func FromVK(mods uint32, vk uint32) (Combo, error) {
	c := Combo{
		Ctrl:  mods&0x0002 != 0,
		Shift: mods&0x0004 != 0,
		Alt:   mods&0x0001 != 0,
		Win:   mods&0x0008 != 0,
	}
	key, ok := keyFromVK(vk)
	if !ok {
		return Combo{}, fmt.Errorf("无法识别按键")
	}
	c.Key = key
	if c.IsReserved() {
		return Combo{}, fmt.Errorf("不能占用系统剪贴板快捷键 Win+V")
	}
	if !c.Ctrl && !c.Shift && !c.Alt && !c.Win {
		return Combo{}, fmt.Errorf("快捷键至少需要一个修饰键（Ctrl、Shift、Alt 或 Win）")
	}
	return c, nil
}

func keyFromVK(vk uint32) (string, bool) {
	if vk >= 'A' && vk <= 'Z' {
		return string(rune(vk)), true
	}
	if vk >= '0' && vk <= '9' {
		return string(rune(vk)), true
	}
	if vk >= 0x70 && vk <= 0x87 {
		return "F" + strconv.Itoa(int(vk-0x70+1)), true
	}
	switch vk {
	case 0x20:
		return "Space", true
	case 0x09:
		return "Tab", true
	case 0x0D:
		return "Enter", true
	case 0x1B:
		return "Esc", true
	case 0x08:
		return "Backspace", true
	case 0x2E:
		return "Delete", true
	case 0x2D:
		return "Insert", true
	case 0x24:
		return "Home", true
	case 0x23:
		return "End", true
	case 0x21:
		return "PageUp", true
	case 0x22:
		return "PageDown", true
	case 0x25:
		return "Left", true
	case 0x26:
		return "Up", true
	case 0x27:
		return "Right", true
	case 0x28:
		return "Down", true
	case 0xBB:
		return "Plus", true
	case 0xBD:
		return "Minus", true
	case 0xBC:
		return "Comma", true
	case 0xBE:
		return "Period", true
	case 0xBF:
		return "Slash", true
	case 0xDC:
		return "Backslash", true
	case 0xBA:
		return "Semicolon", true
	case 0xDE:
		return "Quote", true
	case 0xDB:
		return "LeftBracket", true
	case 0xDD:
		return "RightBracket", true
	case 0xC0:
		return "Grave", true
	}
	return "", false
}
