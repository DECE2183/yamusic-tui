package mainpage

import (
	"charm.land/bubbles/v2/list"
	tea "charm.land/bubbletea/v2"
	"github.com/dece2183/yamusic-tui/config"
	"github.com/dece2183/yamusic-tui/ui/model"
)

type keyboardAction struct {
	label string
	key   *config.Key
}

func (action keyboardAction) Title() string       { return action.label }
func (action keyboardAction) Description() string { return "" }
func (action keyboardAction) FilterValue() string { return action.label }

func newActionsMenu(controls *config.Controls) *list.Model {
	actions := []keyboardAction{
		{"Search", controls.TracksSearch},
		{"Previous playlist", controls.PlaylistsUp},
		{"Next playlist", controls.PlaylistsDown},
		{"Select previous track", controls.CursorUp},
		{"Select next track", controls.CursorDown},
		{"Open selection or play track", controls.Apply},
		{"Play or pause", controls.PlayerPause},
		{"Previous track", controls.PlayerPrevious},
		{"Next track", controls.PlayerNext},
		{"Page up", controls.TracksNextPage},
		{"Page down", controls.TracksPrevPage},
		{"Go back", controls.TracksBack},
		{"Show artist", controls.TracksArtist},
		{"Shuffle", controls.TracksShuffle},
		{"Like or unlike selected track", controls.TracksLike},
		{"Like or unlike playing track", controls.PlayerLike},
		{"Share selected track", controls.TracksShare},
		{"Add selected track to a playlist", controls.TracksAddToPlaylist},
		{"Remove selected track from playlist", controls.TracksRemoveFromPlaylist},
		{"Rename playlist", controls.PlaylistsRename},
		{"Rewind", controls.PlayerRewindBackward},
		{"Fast forward", controls.PlayerRewindForward},
		{"Increase volume", controls.PlayerVolUp},
		{"Decrease volume", controls.PlayerVolDown},
		{"Toggle lyrics", controls.PlayerToggleLyrics},
		{"Cache current track", controls.PlayerCache},
		{"Toggle playlist panel", controls.PlaylistsHide},
		{"Toggle track panel", controls.TracksHide},
		{"Toggle player panel", controls.PlayerHide},
		{"Toggle shortcut help", controls.ShowAllKeys},
		{"Reload library", controls.Reload},
		{"Quit", controls.Quit},
	}
	items := make([]list.Item, 0, len(actions))
	for _, action := range actions {
		if !action.key.IsEmpty() {
			items = append(items, action)
		}
	}
	delegate := list.NewDefaultDelegate()
	delegate.ShowDescription = false
	delegate.SetHeight(1)
	delegate.SetSpacing(0)
	menu := list.New(items, delegate, 54, 18)
	menu.Title = "Actions"
	menu.SetShowStatusBar(false)
	menu.SetFilteringEnabled(false)
	menu.DisableQuitKeybindings()
	return &menu
}

func (m *Model) updateActions(msg tea.KeyPressMsg) tea.Cmd {
	switch msg.Code {
	case tea.KeyEscape:
		m.actions = nil
	case tea.KeyEnter:
		action, ok := m.actions.SelectedItem().(keyboardAction)
		m.actions = nil
		if ok {
			// Replay the configured shortcut through the normal action handlers.
			return model.Cmd(tea.KeyPressMsg{Code: tea.KeyExtended, Text: action.key.Primary()})
		}
	case tea.KeyUp, tea.KeyDown, tea.KeyPgUp, tea.KeyPgDown, tea.KeyHome, tea.KeyEnd:
		var cmd tea.Cmd
		*m.actions, cmd = m.actions.Update(msg)
		return cmd
	default:
		if config.Current.Controls.Actions.Contains(msg.String()) {
			m.actions = nil
		}
	}
	return nil
}
