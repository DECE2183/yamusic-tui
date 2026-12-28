package mainpage

import (
	"strings"
	"unicode"

	tea "charm.land/bubbletea/v2"
)

// shortcutKey uses the PC-101 position reported by the terminal. Text editors
// receive the original event, including composed or pasted text.
func shortcutKey(msg tea.KeyPressMsg) tea.KeyPressMsg {
	key := msg.Key()
	if key.BaseCode < ' ' || key.BaseCode > '~' {
		return msg
	}

	key.Code = key.BaseCode
	key.Text = ""
	key.ShiftedCode = 0
	if key.Mod & ^(tea.ModShift|tea.ModCapsLock|tea.ModNumLock) == 0 {
		char := key.Code
		shift := key.Mod.Contains(tea.ModShift)
		if char >= 'a' && char <= 'z' {
			if shift != key.Mod.Contains(tea.ModCapsLock) {
				char = unicode.ToUpper(char)
			}
		} else if shift {
			const unshifted = "`1234567890-=[]\\;',./"
			const shifted = "~!@#$%^&*()_+{}|:\"<>?"
			if index := strings.IndexRune(unshifted, char); index >= 0 {
				char = rune(shifted[index])
			}
		}
		key.Text = string(char)
	}
	return tea.KeyPressMsg(key)
}
