package provider

import (
	"context"

	"github.com/cliamp/provider-ytmusic/playlist"
)

// Searcher is implemented by providers that support searching for tracks.
type Searcher interface {
	SearchTracks(ctx context.Context, query string, limit int) ([]playlist.Track, error)
}

// Closer is implemented by providers that hold resources (sessions,
// connections) that should be released on shutdown.
type Closer interface {
	Close()
}

// TrackWindow returns one window of a playlist without loading the rest.
// more is true when entries remain after this window.
type TrackWindow interface {
	TracksWindow(playlistID string, offset, limit int) (tracks []playlist.Track, more bool, err error)
}
