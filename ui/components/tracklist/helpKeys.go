package tracklist

import (
	"charm.land/bubbles/v2/key"
	"github.com/dece2183/yamusic-tui/config"
)

type helpKeyMap struct {
	CursorUp           key.Binding
	CursorDown         key.Binding
	PageUp             key.Binding
	PageDown           key.Binding
	Play               key.Binding
	LikeUnlike         key.Binding
	ShowArtist         key.Binding
	AddToPlaylist      key.Binding
	RemoveFromPlaylist key.Binding
	Search             key.Binding
	Share              key.Binding
	Shuffle            key.Binding
	Back               key.Binding
	Reload             key.Binding
	ShowHelp           key.Binding
	CloseHelp          key.Binding
	Actions            key.Binding
	HideTracklist      key.Binding

	HasArtist  bool
	Shafflable bool
}

func newHelpMap() *helpKeyMap {
	controls := config.Current.Controls
	return &helpKeyMap{
		CursorUp:           key.NewBinding(controls.CursorUp.Binding(), controls.CursorUp.Help("up")),
		CursorDown:         key.NewBinding(controls.CursorDown.Binding(), controls.CursorDown.Help("down")),
		PageUp:             key.NewBinding(controls.TracksNextPage.Binding(), controls.TracksNextPage.Help("page up")),
		PageDown:           key.NewBinding(controls.TracksPrevPage.Binding(), controls.TracksPrevPage.Help("page down")),
		Play:               key.NewBinding(controls.Apply.Binding(), controls.Apply.Help("play")),
		LikeUnlike:         key.NewBinding(controls.TracksLike.Binding(), controls.TracksLike.Help("like/unlike")),
		ShowArtist:         key.NewBinding(controls.TracksArtist.Binding(), controls.TracksArtist.Help("artist")),
		AddToPlaylist:      key.NewBinding(controls.TracksAddToPlaylist.Binding(), controls.TracksAddToPlaylist.Help("add to")),
		RemoveFromPlaylist: key.NewBinding(controls.TracksRemoveFromPlaylist.Binding(), controls.TracksRemoveFromPlaylist.Help("remove")),
		Search:             key.NewBinding(controls.TracksSearch.Binding(), controls.TracksSearch.Help("search")),
		Share:              key.NewBinding(controls.TracksShare.Binding(), controls.TracksShare.Help("share")),
		Shuffle:            key.NewBinding(controls.TracksShuffle.Binding(), controls.TracksShuffle.Help("shuffle")),
		Back:               key.NewBinding(controls.TracksBack.Binding(), controls.TracksBack.Help("back")),
		Reload:             key.NewBinding(controls.Reload.Binding(), controls.Reload.Help("reload")),
		HideTracklist:      key.NewBinding(controls.TracksHide.Binding(), controls.TracksHide.Help("hide")),
		ShowHelp:           key.NewBinding(controls.ShowAllKeys.Binding(), controls.ShowAllKeys.Help("show keys")),
		CloseHelp:          key.NewBinding(controls.ShowAllKeys.Binding(), controls.ShowAllKeys.Help("hide keys")),
		Actions:            key.NewBinding(controls.Actions.Binding(), controls.Actions.Help("actions")),
	}
}

func (k helpKeyMap) ShortHelp() []key.Binding {
	if k.HasArtist {
		return []key.Binding{k.CursorUp, k.CursorDown, k.Play, k.LikeUnlike, k.ShowArtist, k.ShowHelp, k.Actions}
	}
	return []key.Binding{k.CursorUp, k.CursorDown, k.Play, k.LikeUnlike, k.ShowHelp, k.Actions}
}

func (k helpKeyMap) FullHelp() [][]key.Binding {
	bindings := [][]key.Binding{
		{k.CursorUp, k.CursorDown, k.PageUp, k.PageDown},
		{k.Play, k.LikeUnlike, k.AddToPlaylist, k.RemoveFromPlaylist},
		{k.Search, k.Share},
	}

	if k.HasArtist {
		bindings[2] = append(bindings[2], k.ShowArtist)
	}
	if k.Shafflable {
		bindings[2] = append(bindings[2], k.Shuffle)
	}

	return append(bindings, []key.Binding{k.Reload, k.HideTracklist, k.CloseHelp, k.Back, k.Actions})
}

func (k helpKeyMap) HelpHeight() int {
	maxLines := 0
	keys := k.FullHelp()
	for i := range keys {
		if len(keys[i]) > maxLines {
			maxLines = len(keys[i])
		}
	}
	return maxLines
}
