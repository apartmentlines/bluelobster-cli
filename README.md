# bluelobster-cli

A CLI client for the [Blue Lobster v1 API](https://api.bluelobster.ai/api/v1).

## Installation

Install with:

```sh
go install github.com/thehunmonkgroup/bluelobster-cli@latest
```

Build locally with Go 1.23+:

```sh
go build
```

## Quick Start

If `BLUELOBSTER_API_TOKEN` is set, the CLI uses it automatically by default:

```sh
export BLUELOBSTER_API_TOKEN=your_token
bluelobster-cli instances list
```

To store configuration instead, use one of:

```sh
bluelobster-cli config --apiToken your_token
# Set a custom variable name to read the API token from 
bluelobster-cli config --apiTokenEnvVar CUSTOM_API_TOKEN
```

You can also pass `--apiToken` or `--apiTokenEnvVar` on individual commands.

## Configuration Notes

The default API base URL is `https://api.bluelobster.ai/api/v1`.

To use a different API endpoint:

```sh
bluelobster-cli config --serviceUrl https://example.com/api/v1
```

`bluelobster-cli config` writes only the values you explicitly pass, so the config file stays minimal instead of being populated with default values.

Custom `http://` service URLs are rejected unless you explicitly opt in with `--allowInsecureHTTP` or store that setting with `bluelobster-cli config`.

If you switch between stored auth types, the CLI warns and asks for confirmation before replacing the existing config entry.

## Common Commands

```sh
# TODO: AI coding agent, please complete this after the CLI code has been written
```

Use `bluelobster-cli --help` or `bluelobster-cli <command> --help` for the full command surface.

## Deploy an Instance

TODO: AI coding agent, please complete this after the CLI code has been written

## Modify or Access an Instance

TODO: AI coding agent, please complete this after the CLI code has been written
