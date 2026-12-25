package api

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

type premiereTestTransport func(*http.Request) (*http.Response, error)

func (transport premiereTestTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	return transport(req)
}

func TestPremiere(t *testing.T) {
	previous := httpClient
	t.Cleanup(func() { httpClient = previous })
	httpClient.Transport = premiereTestTransport(func(req *http.Request) (*http.Response, error) {
		var payload string
		switch req.URL.Path {
		case "/feed":
			payload = `{"result":{"generatedPlaylists":[
				{"type":"playlistOfTheDay","ready":true,"data":{"kind":111,"owner":{"uid":42}}},
				{"type":"recentTracks","ready":false},
				{"type":"recentTracks","ready":true,"data":{"kind":123,"owner":{"uid":42},"title":"Премьера"}}
			]}}`
		case "/users/42/playlists":
			if query := req.URL.Query(); query.Get("kinds") != "123" || query.Get("rich-tracks") != "true" {
				t.Fatalf("unexpected playlist query: %v", query)
			}
			payload = `{"result":[{"trackCount":2,"tracks":[{"track":{"id":"fixture","available":true}}]}]}`
		default:
			t.Fatalf("unexpected request: %s", req.URL.Path)
		}
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(payload))}, nil
	})

	client := &YaMusicClient{token: "test"}
	premiere, err := client.Premiere()
	if err != nil || premiere == nil || premiere.Title != "Премьера" {
		t.Fatalf("Premiere() = %v, %v", premiere, err)
	}
	tracks, err := client.PlaylistTracks(premiere.Kind, premiere.Owner.Uid, false)
	if err != nil || len(tracks) != 1 || tracks[0].Id != "fixture" {
		t.Fatalf("PlaylistTracks() = %v, %v", tracks, err)
	}
}
