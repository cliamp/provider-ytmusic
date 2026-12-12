package resolve

import (
	"context"
	"github.com/cliamp/provider-ytmusic/playlist"
	cliamp "github.com/cliamp/provider-ytmusic/sdk"
)

func FetchUserPlaylists(browser string) ([]playlist.PlaylistInfo, error) {
	var out []playlist.PlaylistInfo
	err := cliamp.Call("catalog.playlists", nil, &out)
	return out, err
}
func ResolveYTDLBatch(page string, start, count int, browser string) ([]playlist.Track, error) {
	return ResolveYTDLBatchContext(context.Background(), page, start, count, browser)
}
func ResolveYTDLBatchContext(ctx context.Context, page string, start, count int, browser string) ([]playlist.Track, error) {
	tracks, _, err := ResolveYTDLBatchPageContext(ctx, page, start, count, browser)
	return tracks, err
}
func ResolveYTDLBatchPageContext(ctx context.Context, page string, start, count int, browser string) ([]playlist.Track, int, error) {
	var out struct {
		Tracks  []playlist.Track
		Entries int
	}
	if err := ctx.Err(); err != nil {
		return nil, 0, err
	}
	err := cliamp.Call("catalog.batch", map[string]any{"url": page, "start": start, "count": count}, &out)
	return out.Tracks, out.Entries, err
}
