package playlist

import (
	"github.com/dece2183/yamusic-tui/config"
	"github.com/dece2183/yamusic-tui/ui/model"
	"github.com/dece2183/yamusic-tui/ui/style"

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/list"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

type Control uint

const (
	CURSOR_UP Control = iota
	CURSOR_DOWN
	RENAME
	TOGGLE_VIEW
)

type PlaylistType = uint64

const (
	NONE PlaylistType = iota
	MYWAVE
	LIKES
	LOCAL
	ALBUMS
	// Should be the last to detect downloaded user playlists
	USER
)

var emptyItem = Item{Name: "", Kind: NONE, Active: false, Subitem: false}

func ItemEmpty() *Item {
	return &emptyItem
}

func ItemCategory(name string) *Item {
	return &Item{Name: name, Kind: NONE, Active: false, Subitem: false}
}

type Model struct {
	program       *tea.Program
	list          list.Model
	help          help.Model
	Hidden        bool
	helpMap       *helpKeyMap
	width, height int
}

func New(p *tea.Program, title string) *Model {
	m := &Model{
		program: p,
		help:    help.New(),
		helpMap: newHelpMap(),
	}

	controls := config.Current.Controls
	m.list = list.New([]list.Item{}, ItemDelegate{programm: p}, 512, 512)
	m.list.Title = title
	m.list.SetShowStatusBar(false)
	m.list.Styles.Title = m.list.Styles.Title.Foreground(style.AccentColor).UnsetBackground().Padding(0)
	m.list.KeyMap = list.KeyMap{
		CursorUp:   key.NewBinding(controls.PlaylistsUp.Binding(), controls.PlaylistsUp.Help("up")),
		CursorDown: key.NewBinding(controls.PlaylistsDown.Binding(), controls.PlaylistsDown.Help("down")),
	}
	m.list.SetShowHelp(false)

	return m
}

func (m *Model) Init() tea.Cmd {
	return nil
}

func (m *Model) View() string {
	if m.Hidden {
		return ""
	}

	selected, _ := m.list.SelectedItem().(*Item)
	m.helpMap.Renamable = selected != nil && selected.Kind >= USER
	hp := lipgloss.NewStyle().PaddingLeft(2).MaxWidth(m.list.Width()).Render(m.help.View(m.helpMap))
	m.list.SetHeight(max(1, m.height-style.SideBoxStyle.GetVerticalFrameSize()-lipgloss.Height(hp)-1))
	content := lipgloss.JoinVertical(lipgloss.Left, m.list.View(), "", hp)
	return style.SideBoxStyle.Width(m.width).Height(m.height).Render(content)
}

func (m *Model) Update(message tea.Msg) (*Model, tea.Cmd) {
	var (
		cmd  tea.Cmd
		cmds []tea.Cmd
	)

	switch msg := message.(type) {
	case tea.KeyPressMsg:
		controls := config.Current.Controls
		keypress := msg.String()

		switch {
		case controls.ShowAllKeys.Contains(keypress):
			m.help.ShowAll = !m.help.ShowAll
		case controls.PlaylistsUp.Contains(keypress):
			m.list, cmd = m.list.Update(msg)

			for len(m.list.Items()) > 0 && m.list.Index() > 0 && !m.list.SelectedItem().(*Item).Active {
				m.list.CursorUp()
			}

			cmds = append(cmds, cmd)
			cmds = append(cmds, model.Cmd(CURSOR_UP))
		case controls.PlaylistsDown.Contains(keypress):
			m.list, cmd = m.list.Update(msg)

			for m.list.Index() < len(m.list.Items())-1 && !m.list.SelectedItem().(*Item).Active {
				m.list.CursorDown()
			}

			cmds = append(cmds, cmd)
			cmds = append(cmds, model.Cmd(CURSOR_DOWN))
		case controls.PlaylistsRename.Contains(keypress):
			cmds = append(cmds, model.Cmd(RENAME))
		case controls.PlaylistsHide.Contains(keypress):
			m.Hidden = !m.Hidden
			cmds = append(cmds, model.Cmd(TOGGLE_VIEW))
		}
	}

	return m, tea.Batch(cmds...)
}

func (m *Model) GetFirst(kind PlaylistType) (*Item, int) {
	var pl *Item
	items := m.list.Items()
	for i := range items {
		pl = items[i].(*Item)
		if pl.Kind == kind {
			return pl, i
		}
	}
	return nil, -1
}

func (m *Model) Items() []*Item {
	litems := m.list.Items()
	items := make([]*Item, len(litems))
	for i := range litems {
		items[i] = litems[i].(*Item)
	}
	return items
}

func (m *Model) Reset() tea.Cmd {
	return m.list.SetItems([]list.Item{})
}

func (m *Model) SetItems(items []*Item) tea.Cmd {
	newItems := make([]list.Item, len(items))
	for i := 0; i < len(items); i++ {
		newItems[i] = items[i]
	}
	return m.list.SetItems(newItems)
}

func (m *Model) InsertItem(index int, item *Item) tea.Cmd {
	if index < 0 {
		index = len(m.list.Items()) + 1
	}
	return m.list.InsertItem(index, item)
}

func (m *Model) SetItem(index int, item *Item) tea.Cmd {
	return m.list.SetItem(index, item)
}

func (m *Model) RemoveItem(index int) {
	m.list.RemoveItem(index)
}

func (m *Model) SelectedItem() *Item {
	return m.list.SelectedItem().(*Item)
}

func (m *Model) Index() int {
	return m.list.Index()
}

func (m *Model) Select(index int) {
	m.list.Select(index)
}

func (m *Model) SetSize(w, h int) {
	m.width = w
	m.height = h
	m.list.SetSize(max(1, w-style.SideBoxStyle.GetHorizontalFrameSize()), h)
}

func (m *Model) SetWidth(w int) {
	m.SetSize(w, m.height)
}

func (m *Model) Width() int {
	return m.width
}

func (m *Model) SetHeight(h int) {
	m.SetSize(m.width, h)
}

func (m *Model) Height() int {
	return m.height
}
