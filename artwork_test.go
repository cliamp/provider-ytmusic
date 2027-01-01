package main

import (
	"errors"
	"strings"
	"testing"

	"github.com/cliamp/provider-ytmusic/playlist"
	cliamp "github.com/cliamp/provider-ytmusic/sdk"
)

func TestYouTubeVideoIDAndThumbnail(t *testing.T) {
	tests := []struct {
		name      string
		rawURL    string
		wantID    string
		wantThumb string
	}{
		{
			name:      "youtube watch",
			rawURL:    "https://www.youtube.com/watch?v=dQw4w9WgXcQ",
			wantID:    "dQw4w9WgXcQ",
			wantThumb: "https://i.ytimg.com/vi/dQw4w9WgXcQ/mqdefault.jpg",
		},
		{
			name:      "youtube music watch",
			rawURL:    "https://music.youtube.com/watch?v=abc_123-XYZ&list=LM",
			wantID:    "abc_123-XYZ",
			wantThumb: "https://i.ytimg.com/vi/abc_123-XYZ/mqdefault.jpg",
		},
		{
			name:      "youtu.be short link",
			rawURL:    "https://youtu.be/dQw4w9WgXcQ?t=42",
			wantID:    "dQw4w9WgXcQ",
			wantThumb: "https://i.ytimg.com/vi/dQw4w9WgXcQ/mqdefault.jpg",
		},
		{
			name:      "shorts link",
			rawURL:    "https://www.youtube.com/shorts/short_ID123/extra",
			wantID:    "short_ID123",
			wantThumb: "https://i.ytimg.com/vi/short_ID123/mqdefault.jpg",
		},
		{
			name:      "live link",
			rawURL:    "https://www.youtube.com/live/live-ID_456",
			wantID:    "live-ID_456",
			wantThumb: "https://i.ytimg.com/vi/live-ID_456/mqdefault.jpg",
		},
		{
			name:      "non-youtube URL",
			rawURL:    "https://example.org/watch?v=dQw4w9WgXcQ",
			wantID:    "",
			wantThumb: "",
		},
		{
			name:      "invalid id characters",
			rawURL:    "https://www.youtube.com/watch?v=bad/id",
			wantID:    "",
			wantThumb: "",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := youtubeVideoID(tc.rawURL); got != tc.wantID {
				t.Errorf("youtubeVideoID(%q) = %q, want %q", tc.rawURL, got, tc.wantID)
			}
			if got := youtubeThumbnailURL(tc.rawURL); got != tc.wantThumb {
				t.Errorf("youtubeThumbnailURL(%q) = %q, want %q", tc.rawURL, got, tc.wantThumb)
			}
		})
	}
}

func TestRowsPopulatesAlbumArtURL(t *testing.T) {
	got, err := rows([]playlist.Track{
		{Path: "https://www.youtube.com/watch?v=dQw4w9WgXcQ", Title: "Song"},
		{Path: "https://www.youtube.com/watch?v=abc12345678", Title: "Explicit", AlbumArtURL: "https://i.ytimg.com/vi/abc12345678/maxresdefault.jpg"},
		{Path: "https://example.org/track", Title: "Other"},
	}, nil)
	if err != nil {
		t.Fatalf("rows() error = %v", err)
	}
	items := got.([]map[string]any)
	if items[0]["album_art_url"] != "https://i.ytimg.com/vi/dQw4w9WgXcQ/mqdefault.jpg" {
		t.Errorf("items[0].album_art_url = %v", items[0]["album_art_url"])
	}
	if items[1]["album_art_url"] != "https://i.ytimg.com/vi/abc12345678/maxresdefault.jpg" {
		t.Errorf("items[1].album_art_url = %v", items[1]["album_art_url"])
	}
	if items[2]["album_art_url"] != "" {
		t.Errorf("items[2].album_art_url = %v, want empty", items[2]["album_art_url"])
	}
}

func TestResolveArtworkProbesMaxresAndCaches(t *testing.T) {
	artworkMu.Lock()
	clear(artworkCache)
	artworkMu.Unlock()

	prev := cliamp.Call
	t.Cleanup(func() {
		cliamp.Call = prev
		artworkMu.Lock()
		clear(artworkCache)
		artworkMu.Unlock()
	})

	calls := 0
	statusByID := map[string]int{
		"maxresOK123": 200,
		"noMaxres123": 404,
	}
	cliamp.Call = func(method string, params, result any) error {
		calls++
		if method != "http.request" {
			t.Fatalf("unexpected method %q", method)
		}
		m := params.(map[string]any)
		if m["method"] != "HEAD" {
			t.Fatalf("method = %v, want HEAD", m["method"])
		}
		u := m["url"].(string)
		if strings.Contains(u, "netErr12345") {
			return errors.New("dial timeout")
		}
		out := result.(*struct {
			Status int `json:"status"`
		})
		for id, code := range statusByID {
			if strings.Contains(u, id) {
				out.Status = code
				return nil
			}
		}
		out.Status = 404
		return nil
	}

	got1 := resolveArtwork(playlist.Track{Path: "https://music.youtube.com/watch?v=maxresOK123"})
	if got1 != "https://i.ytimg.com/vi/maxresOK123/maxresdefault.jpg" {
		t.Fatalf("maxresOK123 = %q", got1)
	}
	// Second call hits cache.
	got1Cached := resolveArtwork(playlist.Track{Path: "https://music.youtube.com/watch?v=maxresOK123"})
	if got1Cached != got1 || calls != 1 {
		t.Fatalf("cached call = %q, calls = %d, want 1", got1Cached, calls)
	}

	got2 := resolveArtwork(playlist.Track{Path: "https://www.youtube.com/watch?v=noMaxres123"})
	if got2 != "https://i.ytimg.com/vi/noMaxres123/mqdefault.jpg" {
		t.Fatalf("noMaxres123 = %q", got2)
	}
	_ = resolveArtwork(playlist.Track{Path: "https://www.youtube.com/watch?v=noMaxres123"})
	if calls != 2 {
		t.Fatalf("404 fallback should be cached, calls = %d, want 2", calls)
	}

	gotErr := resolveArtwork(playlist.Track{Path: "https://www.youtube.com/watch?v=netErr12345"})
	if gotErr != "https://i.ytimg.com/vi/netErr12345/mqdefault.jpg" {
		t.Fatalf("netErr12345 = %q", gotErr)
	}
	_ = resolveArtwork(playlist.Track{Path: "https://www.youtube.com/watch?v=netErr12345"})
	if calls != 4 {
		t.Fatalf("transient error should not be cached, calls = %d, want 4", calls)
	}
}

func TestThumbnailsPreferredURL(t *testing.T) {
	tests := []struct {
		name   string
		thumbs thumbnails
		want   string
	}{
		{
			name:   "prefers maxres over medium and high",
			thumbs: thumbnails{Maxres: thumbnail{"https://i.ytimg.com/a/maxres.jpg"}, Medium: thumbnail{"https://i.ytimg.com/a/mq.jpg"}, High: thumbnail{"https://i.ytimg.com/a/hq.jpg"}},
			want:   "https://i.ytimg.com/a/maxres.jpg",
		},
		{
			name:   "prefers 16:9 medium over 4:3 high",
			thumbs: thumbnails{Medium: thumbnail{"https://i.ytimg.com/a/mq.jpg"}, High: thumbnail{"https://i.ytimg.com/a/hq.jpg"}},
			want:   "https://i.ytimg.com/a/mq.jpg",
		},
		{
			name:   "ignores non-https",
			thumbs: thumbnails{Maxres: thumbnail{"http://insecure.example/a.jpg"}, Default: thumbnail{"https://i.ytimg.com/a/default.jpg"}},
			want:   "https://i.ytimg.com/a/default.jpg",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.thumbs.preferredURL(); got != tc.want {
				t.Errorf("preferredURL() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestWrapCookieError(t *testing.T) {
	tests := []struct {
		name    string
		browser string
		err     error
		wantSub string
	}{
		{
			name:    "brave v11 cookie decryption error gets keyring hint",
			browser: "brave",
			err:     errors.New("yt-dlp: WARNING: cannot decrypt v11 cookies: no key found"),
			wantSub: `cookies_from = "brave+gnomekeyring" or "brave+kwallet"`,
		},
		{
			name:    "browser with profile preserves profile suffix",
			browser: "chrome:Default",
			err:     errors.New("yt-dlp: BASICTEXT fallback failed"),
			wantSub: `cookies_from = "chrome+gnomekeyring:Default" or "chrome+kwallet:Default"`,
		},
		{
			name:    "already has keyring does not append hint",
			browser: "brave+gnomekeyring",
			err:     errors.New("yt-dlp: cannot decrypt v11 cookies: no key found"),
			wantSub: "",
		},
		{
			name:    "unrelated error does not append hint",
			browser: "firefox",
			err:     errors.New("yt-dlp: network unreachable"),
			wantSub: "",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := wrapCookieError(tc.browser, tc.err)
			if tc.wantSub == "" {
				if strings.Contains(got.Error(), "hint:") {
					t.Errorf("unexpected hint in %q", got.Error())
				}
				return
			}
			if !strings.Contains(got.Error(), tc.wantSub) {
				t.Errorf("error = %q, want substring %q", got.Error(), tc.wantSub)
			}
		})
	}
}

func TestMusicPlaylistsFilter(t *testing.T) {
	t.Run("all explicit Name=ID skips fetchPlaylists on music view only", func(t *testing.T) {
		fetchCalls := 0
		provs := NewCookieProviders("chrome+gnomekeyring")
		provs.All.base.fetchFn = func(string) ([]playlist.PlaylistInfo, error) {
			fetchCalls++
			return []playlist.PlaylistInfo{
				{ID: "PL1", Name: "One"},
				{ID: "PL2", Name: "Two"},
			}, nil
		}
		provs.Music.musicPlaylists = parseMusicPlaylists("Blues=PLxxxx, Choir=PLyyyy, LM=LM, Dup=PLxxxx")

		musicLists, err := provs.Music.Playlists()
		if err != nil {
			t.Fatalf("Music.Playlists() error = %v", err)
		}
		if fetchCalls != 0 {
			t.Fatalf("fetchCalls = %d, want 0 when all entries are Name=ID", fetchCalls)
		}
		if len(musicLists) != 3 || musicLists[0].ID != "LM" || musicLists[1].ID != "PLxxxx" || musicLists[1].Name != "Blues" || musicLists[2].ID != "PLyyyy" || musicLists[2].Name != "Choir" {
			t.Fatalf("Music.Playlists() = %+v", musicLists)
		}

		// Video and All views remain unaffected.
		videoLists, err := provs.Video.Playlists()
		if err != nil {
			t.Fatalf("Video.Playlists() error = %v", err)
		}
		if fetchCalls != 1 || len(videoLists) != 3 {
			t.Fatalf("Video.Playlists() fetchCalls=%d lists=%+v", fetchCalls, videoLists)
		}
	})

	t.Run("name, ID and Name=ID filter fetched playlists in order", func(t *testing.T) {
		provs := NewCookieProviders("firefox")
		provs.All.base.fetchFn = func(string) ([]playlist.PlaylistInfo, error) {
			return []playlist.PlaylistInfo{
				{ID: "LM", Name: "Liked Music", TrackCount: 42},
				{ID: "PLa", Name: "Jazz Classics", TrackCount: 15},
				{ID: "PLb", Name: "Cooking Videos", TrackCount: 80},
				{ID: "PLc", Name: "Ambient Focus", TrackCount: 30},
			}, nil
		}
		provs.Music.musicPlaylists = parseMusicPlaylists("ambient focus, PLa, Custom=PLext")

		got, err := provs.Music.Playlists()
		if err != nil {
			t.Fatalf("Music.Playlists() error = %v", err)
		}
		if len(got) != 4 {
			t.Fatalf("len(got) = %d, want 4: %+v", len(got), got)
		}
		if got[0].ID != "LM" || got[0].TrackCount != 42 {
			t.Errorf("got[0] = %+v, want LM with count 42", got[0])
		}
		if got[1].ID != "PLc" || got[1].Name != "Ambient Focus" {
			t.Errorf("got[1] = %+v, want PLc", got[1])
		}
		if got[2].ID != "PLa" || got[2].Name != "Jazz Classics" {
			t.Errorf("got[2] = %+v, want PLa", got[2])
		}
		if got[3].ID != "PLext" || got[3].Name != "Custom" {
			t.Errorf("got[3] = %+v, want PLext", got[3])
		}
	})
}
