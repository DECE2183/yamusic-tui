package tracker

import (
	"strings"
	"testing"

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/progress"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/dece2183/yamusic-tui/config"
	"github.com/dece2183/yamusic-tui/ui/style"
)

func TestVolumeStaysBesideProgress(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	if err := config.InitialLoad(); err != nil {
		t.Fatal(err)
	}
	style.Apply(config.Current.Style)
	likes := make(map[string]bool)
	model := &Model{
		help: help.New(), helpMap: newHelpMap(),
		progress:  progress.New(progress.WithoutPercentage()),
		volumeBar: progress.New(progress.WithWidth(style.VolumeIndicatorWidth)),
		volume:    0.74, likesMap: &likes,
	}
	model.SetWidth(132)
	view := model.View()
	if got := lipgloss.Width(view); got != 132 {
		t.Errorf("player width = %d, want 132", got)
	}
	for _, line := range strings.Split(ansi.Strip(view), "\n") {
		if strings.Contains(line, style.IconStop) && strings.Contains(line, "74%") {
			return
		}
	}
	t.Error("volume percentage wrapped onto a separate row")
}
