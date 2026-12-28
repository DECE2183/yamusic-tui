package tracklist

import (
	"fmt"
	"io"
	"time"

	"charm.land/bubbles/v2/list"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/dece2183/yamusic-tui/ui/style"
)

type ItemDelegate struct {
	likesMap *map[string]bool
	cacheMap *map[string]bool
}

func (d ItemDelegate) Height() int {
	return 3
}

func (d ItemDelegate) Spacing() int {
	return 0
}

func (d ItemDelegate) Update(msg tea.Msg, m *list.Model) tea.Cmd {
	return nil
}

func (d ItemDelegate) Render(w io.Writer, m list.Model, index int, listItem list.Item) {
	item, ok := listItem.(Item)
	if !ok {
		return
	}

	var stl lipgloss.Style
	if index == m.Index() {
		stl = style.TrackListActiveStyle
	} else {
		stl = style.TrackListStyle
		if index == m.Index()-1 {
			stl = stl.PaddingBottom(0)
		}
		if index%m.Paginator.PerPage == 0 {
			stl = stl.PaddingTop(1)
		}
	}

	width := max(1, m.Width()-stl.GetHorizontalFrameSize())

	var content string
	if item.Album != nil {
		albumMeta := fmt.Sprintf("%d tracks", item.Album.TrackCount)
		if item.Album.Year > 0 {
			albumMeta = fmt.Sprintf("%d · %s", item.Album.Year, albumMeta)
		}
		albumMeta = style.TrackVersionStyle.Render(albumMeta)

		addInfoLen := lipgloss.Width(albumMeta)
		maxLen := max(0, width-addInfoLen)

		var albumTitle string
		if item.IsPlaying {
			albumTitle = style.AccentTextStyle.Render(style.IconPlay) + " "
		}
		albumTitle += style.TrackTitleStyle.Render(item.Album.Title)
		albumTitle = style.FitLine(albumTitle, maxLen)
		albumArtist := style.FitLine(style.TrackArtistStyle.Render(item.Artists), maxLen)

		content = lipgloss.JoinVertical(lipgloss.Left, albumTitle, albumArtist)
		content = lipgloss.JoinHorizontal(lipgloss.Top, content, style.ClipLine(albumMeta, width))
	} else {
		var (
			trackTitle       string
			trackTitleStyle  lipgloss.Style
			trackArtistStyle lipgloss.Style
		)

		if item.IsSuggestion {
			trackTitleStyle = style.TrackTitleStyle.Foreground(style.InactiveTextColor)
			trackArtistStyle = style.TrackArtistStyle.Foreground(style.InactiveTextColor)
			trackTitle += "~ "
		} else {
			trackTitleStyle = style.TrackTitleStyle
			trackArtistStyle = style.TrackArtistStyle
		}

		if item.IsPlaying {
			trackTitle = style.AccentTextStyle.Render(style.IconPlay) + " "
		}
		if item.Track.Available {
			trackTitle += trackTitleStyle.Render(item.Track.Title)
		} else {
			trackTitle += trackTitleStyle.Strikethrough(true).Render(item.Track.Title)
		}

		trackVersion := style.TrackVersionStyle.Render(" " + item.Track.Version)
		trackTitle = lipgloss.JoinHorizontal(lipgloss.Top, trackTitle, trackVersion)
		trackArtist := trackArtistStyle.Render(item.Artists)

		durTotal := time.Millisecond * time.Duration(item.Track.DurationMs)
		trackTime := style.TrackVersionStyle.Render(fmt.Sprintf("%d:%02d",
			int(durTotal.Minutes()),
			int(durTotal.Seconds())%60,
		))

		var trackLike string
		if (*d.likesMap)[item.Track.Id] {
			trackLike = style.IconLiked
		} else {
			trackLike = style.IconNotLiked
		}

		var trackCache string
		if (*d.cacheMap)[item.Track.Id] {
			trackCache = style.IconCached
		}

		trackAddInfo := style.TrackAddInfoStyle.Render(trackCache + " " + trackLike + " " + trackTime)
		addInfoLen := lipgloss.Width(trackAddInfo)
		maxLen := max(0, width-addInfoLen)

		trackTitle = style.FitLine(trackTitle, maxLen)
		trackArtist = style.FitLine(trackArtist, maxLen)

		content = lipgloss.JoinVertical(lipgloss.Left, trackTitle, trackArtist)
		content = lipgloss.JoinHorizontal(lipgloss.Top, content, style.ClipLine(trackAddInfo, width))
	}

	fmt.Fprint(w, stl.Render(content))
}
