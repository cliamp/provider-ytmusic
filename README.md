# YouTube Music for cliamp

Install this standalone WebAssembly provider with a cliamp build that supports external Wasm providers. The repository includes `ytmusic.wasm`.

You install plugins at your own risk. Review the source and permissions before you approve a plugin.

```sh
cliamp plugins install cliamp/provider-ytmusic
cliamp setup ytmusic
cliamp --provider ytmusic
```

Install `yt-dlp` on the player host. Use `cookies_from` for the configured browser or enter a Google Desktop OAuth client ID and secret with the YouTube Data API enabled. The same module supplies `yt`, `youtube` and `ytmusic`. Press `Y` to cycle views. Public search does not require sign-in.

## Configuration

Open `cliamp setup` and select **YouTube Music** under **Provider Plugins**. Press `Ctrl+S` to save. Press `p` to open the provider or `d` to make it your startup source.

Use `[plugins.ytmusic]` in `config.toml` for ordinary settings. `cliamp setup ytmusic` puts secret values in the plugin credential store. Restart cliamp after setup.

| Key | Storage |
|---|---|
| `cookies_from` | Plugin config |
| `music_playlists` | Plugin config |
| `client_id` | Plugin config |
| `client_secret` | Credential store |

The module requests these permissions: `provider`, `http`, `credentials`, `browser`, `catalog`. Inspect `plugin.json` for all features.

### Music playlists filter

Set `music_playlists` to limit the **YouTube Music** view to chosen playlists. **Liked Music** stays pinned at the top, and the **YouTube** and **YouTube (All)** views stay unchanged.

```toml
[plugins.ytmusic]
cookies_from = "chrome+gnomekeyring"
music_playlists = "Blues=PLxxxx, Choir=PLyyyy"
```

Each comma-separated entry is a `Name=ID` pair, a playlist ID, or a playlist name. When every entry uses `Name=ID`, the YouTube Music view skips fetching `feed/playlists`, which avoids timeouts on large accounts.

### Linux browser cookies

Chromium-based browsers (Chrome, Brave, Chromium) encrypt cookies with a system keyring. On window managers `yt-dlp` does not recognize (such as Hyprland, Sway, or i3), `cookies_from = "chrome"` falls back to `BASICTEXT` and fails with `cannot decrypt v11 cookies: no key found` (shown in the TUI as `Cannot load YouTube Music`).

Append the keyring using `yt-dlp`'s `browser+keyring` syntax:

```toml
[plugins.ytmusic]
cookies_from = "chrome+gnomekeyring" # or "brave+gnomekeyring", "chromium+gnomekeyring", "chrome+kwallet"
```

Using `+gnomekeyring` requires Python's `secretstorage` package (`python-secretstorage` on Arch, `python3-secretstorage` on Debian/Ubuntu) and an unlocked GNOME Keyring daemon. Run `cliamp provider playlists ytmusic` to see the underlying `yt-dlp` error, then restart cliamp after updating your config.

## Build and test

Use Go 1.26.11 and the cliamp CLI. `plugin.json` declares settings and permissions. The build embeds `setup.json` with the form hints and rules. The SDK and service code are in this repository. The build does not need a cliamp checkout.

```sh
make check
cliamp plugins install ./ytmusic.wasm
```

The unit tests use local fixtures and no personal account. To update an installation from GitHub, run `cliamp plugins update ytmusic`.

## Credits

Main contributors to the YouTube Music provider in cliamp before the move to WebAssembly:

- Lacy Morrow, [@lacymorrow](https://github.com/lacymorrow), built the original YouTube and YouTube Music provider in [bjarneo/cliamp#68](https://github.com/bjarneo/cliamp/pull/68).
- Praveen Raj, [@pc799](https://github.com/pc799), built cookie-backed playlist browse support without OAuth in [bjarneo/cliamp#314](https://github.com/bjarneo/cliamp/pull/314).
- 82Sam, [@Ivyson](https://github.com/Ivyson), added progressive playlist loads for YouTube Music in [bjarneo/cliamp#287](https://github.com/bjarneo/cliamp/pull/287).

## License

The source derives from the cliamp provider. See [LICENSE](LICENSE).
