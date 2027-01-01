package main

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/cliamp/provider-ytmusic/playlist"
	cliamp "github.com/cliamp/provider-ytmusic/sdk"
	"net/url"
	"strings"
	"time"
)

// The three provider entries share one account and one playlist cache.
type views struct {
	*view
	music, video, all *view
}
type view struct {
	*CookieProvider
	account *account
}
type account struct {
	client, secret, token string
	expires               time.Time
}

func youtubeService(c settings) (playlist.Provider, error) {
	providers := NewCookieProviders(c["cookies_from"])
	providers.Music.musicPlaylists = parseMusicPlaylists(c["music_playlists"])
	var user *account
	if c["client_id"] != "" {
		user = &account{client: c["client_id"], secret: c["client_secret"]}
		providers.All.base.fetchFn = user.playlists
	} else if c["cookies_from"] == "" {
		providers.All.base.fetchFn = func(string) ([]playlist.PlaylistInfo, error) { return []playlist.PlaylistInfo{}, nil }
	}
	v := &views{music: &view{providers.Music, user}, video: &view{providers.Video, user}, all: &view{providers.All, user}}
	v.view = v.music
	return v, nil
}
func (v *views) selectView(id string) playlist.Provider {
	switch id {
	case "yt":
		return v.all
	case "youtube":
		return v.video
	}
	return v.music
}
func (v *view) Authenticate() error {
	a := v.account
	if a == nil {
		return errors.New("configure a Google Desktop client ID first")
	}
	verifier := rand.Text() + rand.Text()
	digest := sha256.Sum256([]byte(verifier))
	q := url.Values{"client_id": {a.client}, "response_type": {"code"}, "access_type": {"offline"}, "prompt": {"consent"}, "scope": {"https://www.googleapis.com/auth/youtube.readonly"}, "code_challenge_method": {"S256"}, "code_challenge": {base64.RawURLEncoding.EncodeToString(digest[:])}}
	var result url.Values
	if err := cliamp.Call("browser.oauth", map[string]string{"url": "https://accounts.google.com/o/oauth2/v2/auth?" + q.Encode()}, &result); err != nil {
		return err
	}
	err := a.exchange(url.Values{"grant_type": {"authorization_code"}, "code": {result.Get("code")}, "code_verifier": {verifier}, "redirect_uri": {result.Get("redirect_uri")}})
	if err == nil {
		v.Refresh()
	}
	return err
}

type response struct {
	Status int
	Body   string
}

func (a *account) exchange(form url.Values) error {
	form.Set("client_id", a.client)
	if a.secret != "" {
		form.Set("client_secret", a.secret)
	}
	var resp response
	if err := cliamp.Call("http.post", map[string]any{"url": "https://oauth2.googleapis.com/token", "body": form.Encode(), "headers": map[string]string{"Content-Type": "application/x-www-form-urlencoded"}}, &resp); err != nil {
		return err
	}
	var t struct {
		Access  string `json:"access_token"`
		Refresh string `json:"refresh_token"`
		Seconds int    `json:"expires_in"`
	}
	if resp.Status != 200 || json.Unmarshal([]byte(resp.Body), &t) != nil || t.Access == "" {
		return playlist.ErrNeedsAuth
	}
	a.token = t.Access
	a.expires = time.Now().Add(time.Duration(t.Seconds-30) * time.Second)
	if t.Refresh != "" {
		return cliamp.Call("credentials.set", map[string]string{"key": "refresh_" + a.client, "value": t.Refresh}, nil)
	}
	return nil
}
func (a *account) get(endpoint string, params url.Values, dst any) error {
	if a.token == "" || time.Now().After(a.expires) {
		var refresh string
		if err := cliamp.Call("credentials.get", map[string]string{"key": "refresh_" + a.client}, &refresh); err != nil {
			return err
		}
		if refresh == "" {
			return playlist.ErrNeedsAuth
		}
		if err := a.exchange(url.Values{"grant_type": {"refresh_token"}, "refresh_token": {refresh}}); err != nil {
			return err
		}
	}
	var resp response
	if err := cliamp.Call("http.get", map[string]any{"url": "https://www.googleapis.com/youtube/v3/" + endpoint + "?" + params.Encode(), "headers": map[string]string{"Authorization": "Bearer " + a.token}}, &resp); err != nil {
		return err
	}
	if resp.Status == 401 {
		a.token = ""
		return playlist.ErrNeedsAuth
	}
	if resp.Status != 200 {
		return fmt.Errorf("YouTube returned HTTP %d", resp.Status)
	}
	return json.Unmarshal([]byte(resp.Body), dst)
}

type thumbnail struct {
	URL string `json:"url"`
}

type thumbnails struct {
	Maxres  thumbnail `json:"maxres"`
	Medium  thumbnail `json:"medium"`
	High    thumbnail `json:"high"`
	Default thumbnail `json:"default"`
}

func (t thumbnails) preferredURL() string {
	// Prefer 16:9 bar-free thumbnails (maxres, then medium) over 4:3 (high, default).
	for _, cand := range []string{t.Maxres.URL, t.Medium.URL, t.High.URL, t.Default.URL} {
		if strings.HasPrefix(cand, "https://") {
			return cand
		}
	}
	return ""
}

type page struct {
	NextPageToken string
	Items         []struct {
		ID      string
		Snippet struct {
			Title, VideoOwnerChannelTitle, ChannelTitle, CategoryID string
			ResourceID                                              struct{ VideoID string }
			Thumbnails                                              thumbnails
		}
		ContentDetails struct {
			ItemCount int
			VideoID   string
		}
	}
}

func (a *account) playlists(_ string) ([]playlist.PlaylistInfo, error) {
	params := url.Values{"mine": {"true"}, "part": {"snippet,contentDetails"}, "maxResults": {"50"}}
	var lists []playlist.PlaylistInfo
	for n := 0; n < 100; n++ {
		var p page
		if err := a.get("playlists", params, &p); err != nil {
			return nil, err
		}
		for _, item := range p.Items {
			lists = append(lists, playlist.PlaylistInfo{ID: item.ID, Name: item.Snippet.Title, TrackCount: item.ContentDetails.ItemCount})
		}
		if p.NextPageToken == "" {
			return lists, nil
		}
		params.Set("pageToken", p.NextPageToken)
	}
	return nil, errors.New("playlist page limit exceeded")
}
func (v *view) Tracks(id string) ([]playlist.Track, error) {
	if v.account == nil {
		return v.CookieProvider.Tracks(id)
	}
	tracks, _, err := v.TracksWindow(id, 0, 5000)
	return tracks, err
}
func (v *view) TracksPage(id string, offset int) ([]playlist.Track, int, error) {
	if v.account == nil {
		return v.CookieProvider.TracksPage(id, offset)
	}
	if offset < 0 {
		return nil, 0, errors.New("invalid offset")
	}
	if offset == 0 {
		tracks, err := v.Tracks(id)
		return tracks, 0, err
	}
	tracks, more, err := v.TracksWindow(id, offset, cookiePlaylistBatchSize)
	if err != nil || !more || len(tracks) == 0 {
		return tracks, 0, err
	}
	return tracks, offset + len(tracks), nil
}
func (v *view) TracksWindow(id string, offset, limit int) ([]playlist.Track, bool, error) {
	if v.account == nil {
		return v.CookieProvider.TracksWindow(id, offset, limit)
	}
	if offset < 0 || limit < 0 {
		return nil, false, errors.New("invalid window")
	}
	if limit == 0 {
		limit = 100
	}
	if id == playlistIDLikedMusic {
		id = playlistIDLikedVideos
	}
	q := url.Values{"part": {"snippet,contentDetails"}, "playlistId": {id}, "maxResults": {"50"}}
	var out []playlist.Track
	for n := 0; n < 100; n++ {
		var p page
		if err := v.account.get("playlistItems", q, &p); err != nil {
			return nil, false, err
		}
		ids := []string{}
		for _, item := range p.Items {
			if item.ContentDetails.VideoID != "" {
				ids = append(ids, item.ContentDetails.VideoID)
			}
		}
		music := map[string]bool{}
		if v.kind != KindAll && len(ids) > 0 {
			var info page
			if err := v.account.get("videos", url.Values{"part": {"snippet"}, "id": {strings.Join(ids, ",")}}, &info); err != nil {
				return nil, false, err
			}
			for _, item := range info.Items {
				music[item.ID] = item.Snippet.CategoryID == "10"
			}
		}
		for _, item := range p.Items {
			key := item.ContentDetails.VideoID
			if key == "" || (v.kind != KindAll && music[key] != (v.kind == KindMusic)) {
				continue
			}
			if offset > 0 {
				offset--
				continue
			}
			if len(out) == limit {
				return out, true, nil
			}
			trackPath := "https://www.youtube.com/watch?v=" + url.QueryEscape(key)
			artURL := item.Snippet.Thumbnails.preferredURL()
			if artURL == "" {
				artURL = youtubeThumbnailURL(trackPath)
			}
			out = append(out, playlist.Track{Path: trackPath, Title: item.Snippet.Title, Artist: item.Snippet.VideoOwnerChannelTitle, AlbumArtURL: artURL, Stream: true})
		}
		if p.NextPageToken == "" {
			return out, false, nil
		}
		q.Set("pageToken", p.NextPageToken)
	}
	return out, false, nil
}
func (v *view) SearchTracks(ctx context.Context, q string, n int) ([]playlist.Track, error) {
	return v.CookieProvider.SearchTracks(ctx, q, n)
}
