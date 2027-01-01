// The host owns the configuration, credentials and playback engine.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/cliamp/provider-ytmusic/playlist"
	"github.com/cliamp/provider-ytmusic/provider"
	cliamp "github.com/cliamp/provider-ytmusic/sdk"
)

type settings map[string]string

func connect() (playlist.Provider, error) {
	c := settings{}
	if err := cliamp.Call("config", nil, &c); err != nil {
		return nil, err
	}
	if c == nil {
		c = settings{}
	}
	for _, k := range []string{"client_secret"} {
		var v string
		if err := cliamp.Call("credentials.get", map[string]string{"key": k}, &v); err != nil {
			return nil, err
		}
		if v != "" {
			c[k] = v
		}
	}
	return youtubeService(c)
}

func main() {}

var service playlist.Provider

func init() { cliamp.Handle = handle }

// Track metadata travels with the stable ID through the queue, history and favorites.
func rows(tracks []playlist.Track, err error) (any, error) {
	if err != nil {
		return nil, err
	}
	out := make([]map[string]any, 0, len(tracks))
	for _, t := range tracks {
		path, id := t.Path, ""
		artURL := t.AlbumArtURL
		if artURL == "" {
			artURL = youtubeThumbnailURL(path)
		}

		out = append(out, map[string]any{
			"title": t.Title, "artist": t.Artist, "album": t.Album, "genre": t.Genre,
			"year": t.Year, "track_number": t.TrackNumber, "duration": t.DurationSecs,
			"album_art_url": artURL, "id": id, "path": path, "meta": t.ProviderMeta,
			"unplayable": t.Unplayable, "restricted": t.Restricted, "rating": t.UserRating, "favorite": t.Bookmark, "live": t.Realtime,
		})
	}
	return out, nil
}

func handle(method string, data json.RawMessage) (result any, err error) {
	defer func() {
		if errors.Is(err, playlist.ErrNeedsAuth) {
			err = errors.New("auth_required")
		}
	}()
	if method == "command.check" {
		return "ytmusic", nil
	}
	if method == "app.quit" {
		if v, ok := service.(provider.Closer); ok {
			v.Close()
		}
		return nil, nil
	}
	if service == nil {
		service, err = connect()
		if err != nil {
			return nil, err
		}
	}
	var a struct {
		ID, Name, Query, Sort, View, Stream, Code string
		Limit, Offset, Rating                     int
		Track                                     playlist.Track
		Tracks                                    []playlist.Track
		Favorite, Seekable                        bool
		Position, Elapsed, Duration               float64
	}
	if err := json.Unmarshal(data, &a); err != nil {
		return nil, err
	}
	ctx := context.Background()
	p := service.(*views).selectView(a.View)
	switch method {
	case "provider.playlists":
		return p.Playlists()
	case "provider.tracks":
		return rows(p.Tracks(a.ID))
	case "provider.search":
		return rows(p.(provider.Searcher).SearchTracks(ctx, a.Query, a.Limit))
	case "provider.refresh":
		p.(playlist.Refresher).Refresh()
		return true, nil
	case "provider.page":
		tracks, next, err := p.(provider.TrackPager).TracksPage(a.ID, a.Offset)
		if err != nil {
			return nil, err
		}
		items, err := rows(tracks, nil)
		return map[string]any{"tracks": items, "next": next}, err
	case "provider.window":
		tracks, more, err := p.(provider.TrackWindow).TracksWindow(a.ID, a.Offset, a.Limit)
		if err != nil {
			return nil, err
		}
		items, err := rows(tracks, nil)
		return map[string]any{"tracks": items, "more": more}, err
	case "provider.authenticate":
		return true, p.(playlist.Authenticator).Authenticate()
	case "provider.artwork":
		return resolveArtwork(a.Track), nil
	}
	return nil, fmt.Errorf("unsupported method %q", method)
}
