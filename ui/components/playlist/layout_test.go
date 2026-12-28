package playlist

import (
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/dece2183/yamusic-tui/config"
	"github.com/dece2183/yamusic-tui/ui/style"
)

func TestLongPlaylistNameStaysOnOneRow(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	if err := config.InitialLoad(); err != nil {
		t.Fatal(err)
	}
	style.Apply(config.Current.Style)
	menu := New(nil, "YaMusic")
	menu.SetSize(32, 24)
	item := &Item{Name: "Очень длинное название плейлиста 🎶", Active: true, Subitem: true}
	menu.SetItems([]*Item{item})

	var row strings.Builder
	(ItemDelegate{}).Render(&row, menu.list, menu.Index(), item)
	if got := lipgloss.Height(row.String()); got != 1 {
		t.Fatalf("playlist item is %d rows tall, want 1", got)
	}
	if got := lipgloss.Width(row.String()); got != 30 {
		t.Fatalf("playlist item width = %d, want 30 inside the frame", got)
	}
	view := menu.View()
	if w, h := lipgloss.Size(view); w != 32 || h != 24 {
		t.Errorf("sidebar size = %d × %d, want 32 × 24", w, h)
	}
}
