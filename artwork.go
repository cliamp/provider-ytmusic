package main

import (
	"net/url"
	"strings"
	"sync"

	"github.com/cliamp/provider-ytmusic/playlist"
	cliamp "github.com/cliamp/provider-ytmusic/sdk"
)

const maxArtworkCacheEntries = 1000

var (
	artworkMu    sync.Mutex
	artworkCache = map[string]string{}
)

// youtubeVideoID extracts the video ID from a YouTube or YouTube Music track URL.
func youtubeVideoID(rawURL string) string {
	u, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
		return ""
	}
	host := strings.ToLower(u.Hostname())
	var id string
	switch host {
	case "youtu.be":
		id = strings.Trim(u.Path, "/")
		if i := strings.IndexByte(id, '/'); i >= 0 {
			id = id[:i]
		}
	case "youtube.com", "www.youtube.com", "m.youtube.com", "music.youtube.com":
		switch {
		case u.Path == "/watch":
			id = u.Query().Get("v")
		case strings.HasPrefix(u.Path, "/shorts/"):
			id = firstPathSegment(strings.TrimPrefix(u.Path, "/shorts/"))
		case strings.HasPrefix(u.Path, "/live/"):
			id = firstPathSegment(strings.TrimPrefix(u.Path, "/live/"))
		case strings.HasPrefix(u.Path, "/embed/"):
			id = firstPathSegment(strings.TrimPrefix(u.Path, "/embed/"))
		}
	default:
		return ""
	}
	if !validYouTubeVideoID(id) {
		return ""
	}
	return id
}

func firstPathSegment(s string) string {
	if i := strings.IndexByte(s, '/'); i >= 0 {
		return s[:i]
	}
	return s
}

func validYouTubeVideoID(id string) bool {
	if id == "" || len(id) > 64 {
		return false
	}
	for i := 0; i < len(id); i++ {
		c := id[i]
		if !((c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '-' || c == '_') {
			return false
		}
	}
	return true
}

// youtubeThumbnailURL returns the guaranteed 16:9 thumbnail URL for a YouTube
// video URL without making network requests.
func youtubeThumbnailURL(rawURL string) string {
	id := youtubeVideoID(rawURL)
	if id == "" {
		return ""
	}
	return "https://i.ytimg.com/vi/" + id + "/mqdefault.jpg"
}

// resolveArtwork returns maxresdefault.jpg when YouTube serves it, and falls
// back to mqdefault.jpg. Both are 16:9 without 4:3 letterbox bars.
func resolveArtwork(track playlist.Track) string {
	id := youtubeVideoID(track.Path)
	if id == "" {
		return track.AlbumArtURL
	}
	artworkMu.Lock()
	if cached, ok := artworkCache[id]; ok {
		artworkMu.Unlock()
		return cached
	}
	artworkMu.Unlock()

	maxres := "https://i.ytimg.com/vi/" + id + "/maxresdefault.jpg"
	fallback := "https://i.ytimg.com/vi/" + id + "/mqdefault.jpg"

	var resp struct {
		Status int `json:"status"`
	}
	err := cliamp.Call("http.request", map[string]any{"method": "HEAD", "url": maxres}, &resp)
	if err != nil {
		return fallback
	}
	chosen := fallback
	if resp.Status == 200 {
		chosen = maxres
	}
	if resp.Status == 200 || resp.Status == 404 {
		artworkMu.Lock()
		if len(artworkCache) >= maxArtworkCacheEntries {
			clear(artworkCache)
		}
		artworkCache[id] = chosen
		artworkMu.Unlock()
	}
	return chosen
}
