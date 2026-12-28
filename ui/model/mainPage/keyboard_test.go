package mainpage

import (
	"testing"

	tea "charm.land/bubbletea/v2"
)

func TestShortcutUsesReportedBaseKey(t *testing.T) {
	tests := []struct {
		name string
		key  tea.Key
		want string
	}{
		{"AZERTY letters", tea.Key{Code: 'a', BaseCode: 'q', Text: "a"}, "q"},
		{"Greek punctuation", tea.Key{Code: 'σ', BaseCode: ']', Text: "σ"}, "]"},
		{"shifted punctuation", tea.Key{Code: 'σ', BaseCode: '/', Mod: tea.ModShift, Text: "Σ"}, "?"},
		{"control", tea.Key{Code: 'а', BaseCode: 'f', Mod: tea.ModCtrl}, "ctrl+f"},
		{"unchanged when base key is absent", tea.Key{Code: 'ъ', Text: "ъ"}, "ъ"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			original := tea.KeyPressMsg(tt.key)
			if got := shortcutKey(original).String(); got != tt.want {
				t.Errorf("shortcut = %q, want %q", got, tt.want)
			}
			if original.Text != tt.key.Text {
				t.Error("original event text changed")
			}
		})
	}
}
