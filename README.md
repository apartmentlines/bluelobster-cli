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

Or grab one of the binaries from an official release.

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

To store a default SSH login user for `instances ssh`:

```sh
bluelobster-cli config --sshUser ubuntu
```

## Configuration Notes

By default, config is stored in `config.yml` under the OS user config directory for `bluelobster-cli`. On Linux this is typically `$XDG_CONFIG_HOME/bluelobster-cli/config.yml`, or `~/.config/bluelobster-cli/config.yml` when `XDG_CONFIG_HOME` is not set.

Use `--configDir` to override the config directory location.

Launch templates live under the OS user config directory in `templates/`. On Linux this is typically `$XDG_CONFIG_HOME/bluelobster-cli/templates`, or `~/.config/bluelobster-cli/templates` when `XDG_CONFIG_HOME` is not set.

Use `--templateDir` to override the template directory location.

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
bluelobster-cli health
bluelobster-cli tasks list
bluelobster-cli instances list
bluelobster-cli instances info vm-abc123
bluelobster-cli instances rename my-production-server --name my-renamed-server
bluelobster-cli instances available
bluelobster-cli instances templates
bluelobster-cli instances stats my-production-server
bluelobster-cli instances ssh my-production-server
bluelobster-cli instances backups list my-production-server
bluelobster-cli instances backups restore my-production-server --backupVolid 'pbs:backup/vm/100/2026-04-01T00:00:00Z' --wait
bluelobster-cli backups list
bluelobster-cli backups storage
bluelobster-cli instances firewall get my-production-server
bluelobster-cli instances ips list my-production-server
```

Use `bluelobster-cli --help` or `bluelobster-cli <command> --help` for the full command surface.

## Deploy an Instance

Standard launch:

```sh
bluelobster-cli instances launch \
  --region igl \
  --instanceType v1_gpu_1x_a5000 \
  --username ubuntu \
  --sshKeyFile ~/.ssh/id_ed25519.pub \
  --name my-gpu-instance \
  --templateName UBUNTU-22-04-NV \
  --metadata project=demo \
  --wait
```

Local launch template:

```yaml
region: igl
instanceType: v1_gpu_1x_a5000
username: ubuntu
sshKeyFile: ../keys/id_ed25519.pub
templateName: UBUNTU-22-04-NV
metadata:
  project: demo
  owner: platform
```

If that file is stored as `~/.config/bluelobster-cli/templates/gpu-dev.yml`, launch with:

```sh
bluelobster-cli instances launch --template gpu-dev --wait
```

Explicit launch flags override values loaded from the local template:

```sh
bluelobster-cli instances launch --template gpu-dev --name my-gpu-instance --metadata project=override
```

`--template` loads a local CLI template file. `--templateName` is still the Blue Lobster API field for selecting a VM template.

`sshKeyFile` supports `~` and environment variables such as `${HOME}` in both CLI flags and local template files.

## Modify or Access an Instance

Query logs and console access:

```sh
bluelobster-cli instances log \
  --startTime 2026-04-01T00:00:00Z \
  --endTime 2026-04-13T00:00:00Z

bluelobster-cli instances console my-instance-name
bluelobster-cli instances ssh vm-abc123
bluelobster-cli instances ssh my-instance-name --sshUser someotherusername --extraFlags="-i ~/.ssh/id_ed25519"
```

Backups and task polling:

```sh
bluelobster-cli instances backups create my-instance-name
bluelobster-cli backups delete --volid 'pbs:backup/vm/100/2026-04-01T00:00:00Z'
bluelobster-cli tasks wait task_abc123
```

## Deferred Endpoints

These Blue Lobster endpoints are intentionally not implemented.

- `PUT/DELETE /api/v1/instances/{instance_id}/team`
- `GET /api/v1/teams/{team_id}/instances`
