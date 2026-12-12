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
| `client_id` | Plugin config |
| `client_secret` | Credential store |

The module requests these permissions: `provider`, `http`, `credentials`, `browser`, `catalog`. Inspect `plugin.json` for all features.

## Build and test

Use Go 1.26.11 and the cliamp CLI. `plugin.json` declares settings and permissions. The build embeds `setup.json` with the form hints and rules. The SDK and service code are in this repository. The build does not need a cliamp checkout.

```sh
make check
cliamp plugins install ./ytmusic.wasm
```

The unit tests use local fixtures and no personal account. To update an installation from GitHub, run `cliamp plugins update ytmusic`.

## License

The source derives from the cliamp provider. See [LICENSE](LICENSE).
