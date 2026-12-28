package config

import (
	"slices"
	"testing"

	"github.com/charmbracelet/bubbles/key"
)

func TestShortcutAliases(t *testing.T) {
	controls := *defaultConfig.Controls
	controls.PlaylistsUp = NewKey("[")
	controls.PlaylistsDown = NewKey("]")
	effective := controls.withShortcutAliases()

	for _, test := range []struct {
		binding *Key
		name    string
	}{
		{effective.PlaylistsUp, "х"},
		{effective.PlaylistsDown, "ъ"},
		{effective.PlaylistsUp, "shift+up"},
		{effective.PlaylistsDown, "shift+down"},
		{effective.TracksLike, "д"},
		{effective.PlayerLike, "Д"},
		{effective.TracksSearch, "ctrl+а"},
		{effective.TracksSearch, "f4"},
		{effective.ShowAllKeys, "f1"},
	} {
		if !test.binding.Contains(test.name) ||
			!slices.Contains(key.NewBinding(test.binding.Binding()).Keys(), test.name) {
			t.Errorf("missing alias %q for %v", test.name, test.binding.keyNames)
		}
	}
	if saved, _ := effective.PlaylistsUp.MarshalYAML(); saved != "[" {
		t.Errorf("saved binding includes generated aliases: %v", saved)
	}
}

func TestExplicitShortcutTakesPrecedence(t *testing.T) {
	controls := *defaultConfig.Controls
	controls.PlaylistsUp = NewKey("[")
	controls.PlaylistsDown = NewKey("")
	controls.TracksLike = NewKey("х,shift+up")
	effective := controls.withShortcutAliases()

	for _, name := range []string{"х", "shift+up"} {
		if effective.PlaylistsUp.Contains(name) || !effective.TracksLike.Contains(name) {
			t.Errorf("explicit shortcut %q was overridden", name)
		}
	}
	if effective.PlaylistsDown.Contains("shift+down") {
		t.Error("disabled shortcut was given a fallback")
	}
}
