package playlist

import (
	"fmt"
	"io"

	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/list"
	tea "charm.land/bubbletea/v2"
	"github.com/dece2183/yamusic-tui/ui/style"
)

type ItemDelegate struct {
	programm *tea.Program
}

func (d ItemDelegate) Height() int {
	return 1
}

func (d ItemDelegate) Spacing() int {
	return 0
}

func (d ItemDelegate) Update(message tea.Msg, m *list.Model) tea.Cmd {
	item, ok := m.SelectedItem().(*Item)
	if !ok {
		return nil
	}

	msg, ok := message.(tea.KeyPressMsg)
	if !ok {
		return nil
	}

	if (key.Matches(msg, m.KeyMap.CursorUp) || key.Matches(msg, m.KeyMap.CursorDown)) && item.Active {
		go d.programm.Send(item)
	}

	return nil
}

func (d ItemDelegate) Render(w io.Writer, m list.Model, index int, listItem list.Item) {
	item, ok := listItem.(*Item)
	if !ok {
		return
	}

	row := style.SideBoxItemStyle
	switch {
	case !item.Active && item.Subitem:
		row = style.SideBoxSubItemStyle.Foreground(style.InactiveTextColor)
	case !item.Active:
		row = style.SideBoxInactiveItemStyle
	case item.Subitem && index == m.Index():
		row = style.SideBoxSelSubItemStyle
	case item.Subitem:
		row = style.SideBoxSubItemStyle
	case index == m.Index():
		row = style.SideBoxSelItemStyle
	}
	name := style.ClipLine(item.Name, m.Width()-row.GetHorizontalFrameSize())
	fmt.Fprint(w, row.Width(m.Width()).Render(name))
}
