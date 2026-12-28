package tracklist

import (
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/dece2183/yamusic-tui/api"
	"github.com/dece2183/yamusic-tui/config"
	"github.com/dece2183/yamusic-tui/ui/style"
)

func TestSelectedTrackFitsItsFrame(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	if err := config.InitialLoad(); err != nil {
		t.Fatal(err)
	}
	style.Apply(config.Current.Style)
	likes, cached := make(map[string]bool), make(map[string]bool)
	model := New(nil, &likes, &cached)
	model.SetSize(132, 28)
	item := NewItem(&api.Track{Title: strings.Repeat("Название 🎵 ", 20), Available: true, DurationMs: 220_000})
	item.Artists = "Исполнитель"
	model.SetItems([]Item{item})

	var row strings.Builder
	(ItemDelegate{likesMap: &likes, cacheMap: &cached}).Render(&row, model.list, model.Index(), item)
	if w, h := lipgloss.Size(row.String()); w != 126 || h != 4 {
		t.Fatalf("selected track size = %d × %d, want 126 × 4", w, h)
	}

	view := model.View()
	if w, h := lipgloss.Size(view); w != 132 || h != 28 {
		t.Errorf("track panel size = %d × %d, want 132 × 28", w, h)
	}
	if !strings.Contains(ansi.Strip(view), "3:40│") && !strings.Contains(ansi.Strip(view), "3:40 │") {
		t.Error("track duration is missing from the selected frame")
	}
}
