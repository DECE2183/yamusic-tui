package config

import (
	"reflect"
	"slices"
	"strings"

	"charm.land/bubbles/v2/key"
	"gopkg.in/yaml.v3"
)

type Key struct {
	displayName string
	keyNames    []string
	aliases     []string
}

func NewKey(key string) *Key {
	k := &Key{
		displayName: prepareToDisplay(key),
		keyNames:    prepareToProccess(key),
	}
	return k
}

func (k *Key) IsEmpty() bool {
	return k == nil || len(k.keyNames) == 0
}

// Primary returns the first configured key.
func (k *Key) Primary() string {
	if k.IsEmpty() {
		return ""
	}
	return k.keyNames[0]
}

func (k *Key) Binding() key.BindingOpt {
	return key.WithKeys(append(slices.Clone(k.keyNames), k.aliases...)...)
}

func (k *Key) Help(help string) key.BindingOpt {
	return key.WithHelp(k.displayName, help)
}

func (k *Key) Contains(keyName string) bool {
	return slices.Contains(k.keyNames, keyName) || slices.Contains(k.aliases, keyName)
}

func (k *Key) MarshalYAML() (interface{}, error) {
	return strings.Join(k.keyNames, ","), nil
}

func (k *Key) UnmarshalYAML(val *yaml.Node) error {
	k.displayName = prepareToDisplay(val.Value)
	k.keyNames = prepareToProccess(val.Value)
	return nil
}

// Add alternate shortcut keys once, leaving the saved bindings and text input alone.
func (controls Controls) withShortcutAliases() *Controls {
	fallbacks := map[*Key]string{
		controls.PlaylistsUp:   "shift+up",
		controls.PlaylistsDown: "shift+down",
		controls.TracksSearch:  "f4",
		controls.ShowAllKeys:   "f1",
	}
	fields := reflect.ValueOf(&controls).Elem()
	explicit := make(map[string]bool)
	for i := 0; i < fields.NumField(); i++ {
		for _, name := range fields.Field(i).Interface().(*Key).keyNames {
			explicit[name] = true
		}
	}
	for i := 0; i < fields.NumField(); i++ {
		field := fields.Field(i)
		original := field.Interface().(*Key)
		binding := *original
		binding.aliases = nil
		for _, name := range binding.keyNames {
			if alternate := alternateShortcut(name); alternate != "" && !explicit[alternate] {
				binding.aliases = append(binding.aliases, alternate)
			}
		}
		if fallback := fallbacks[original]; fallback != "" && !explicit[fallback] && !binding.IsEmpty() {
			binding.aliases = append(binding.aliases, fallback)
			binding.displayName += ", " + prepareToDisplay(fallback)
		}
		field.Set(reflect.ValueOf(&binding))
	}
	return &controls
}

var alternateKeys = func() map[rune]rune {
	latin := []rune("qwertyuiop[]asdfghjkl;'zxcvbnm,." + "QWERTYUIOP{}ASDFGHJKL:\"ZXCVBNM<>" + "`~")
	russian := []rune("йцукенгшщзхъфывапролджэячсмитьбю" + "ЙЦУКЕНГШЩЗХЪФЫВАПРОЛДЖЭЯЧСМИТЬБЮ" + "ёЁ")
	aliases := make(map[rune]rune, 2*len(latin))
	for i, char := range latin {
		aliases[char] = russian[i]
		aliases[russian[i]] = char
	}
	return aliases
}()

func alternateShortcut(name string) string {
	start := strings.LastIndexByte(name, '+') + 1
	keys := []rune(name[start:])
	if len(keys) == 1 {
		if alternate, ok := alternateKeys[keys[0]]; ok {
			return name[:start] + string(alternate)
		}
	}
	return ""
}

func prepareToProccess(key string) []string {
	names := make([]string, 0)
	for _, part := range strings.Split(key, ",") {
		if part == "" {
			continue
		}
		if part == "backspace" {
			// contains the substring "space", which must not be substituted.
			names = append(names, "backspace")
			continue
		}
		s := strings.ReplaceAll(part, " ", "space")
		s = strings.ReplaceAll(s, "↑", "up")
		s = strings.ReplaceAll(s, "↓", "down")
		s = strings.ReplaceAll(s, "←", "left")
		s = strings.ReplaceAll(s, "→", "right")
		names = append(names, s)
	}
	return names
}

func prepareToDisplay(key string) string {
	var s = strings.ReplaceAll(key, " ", "space")
	s = strings.ReplaceAll(s, "up", "↑")
	s = strings.ReplaceAll(s, "down", "↓")
	s = strings.ReplaceAll(s, "left", "←")
	s = strings.ReplaceAll(s, "right", "→")
	return s
}
