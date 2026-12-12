# YouTube Music for cliamp

Install this standalone WebAssembly provider with a cliamp build that supports external Wasm providers. The repository includes `ytmusic.wasm`.

```sh
cliamp plugins install cliamp/provider-ytmusic
cliamp plugins setup ytmusic
cliamp --provider ytmusic
```

Install `yt-dlp` on the player host. Use `cookies_from` for the configured browser or enter a Google Desktop OAuth client ID and secret with the YouTube Data API enabled. The same module supplies `yt`, `youtube` and `ytmusic`. Press `Y` to cycle views. Public search does not require sign-in.

## Configuration

Use `[plugins.ytmusic]` in `config.toml` for ordinary settings. `cliamp plugins setup ytmusic` puts secret values in the plugin credential store. Restart cliamp after setup.

| Key | Storage |
|---|---|
| `cookies_from` | Plugin config |
| `client_id` | Plugin config |
| `client_secret` | Credential store |

The module requests these permissions: `provider`, `http`, `credentials`, `browser`, `catalog`. Inspect `plugin.json` for all features.

## Build and test

Use Go 1.26.11 and the cliamp CLI. The SDK and service code are in this repository. The build does not need a cliamp checkout.

```sh
make check
cliamp plugins install ./ytmusic.wasm
```

The unit tests use local fixtures and no personal account. To update an installation from GitHub, run `cliamp plugins update ytmusic`.

## License

The source derives from the cliamp provider. See [LICENSE](LICENSE).
