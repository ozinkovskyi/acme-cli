# Command reference

## `acme login`

Authenticate with an API key.

```
acme login --api-key <key>
```

Stores the key at `~/.acme/credentials` (mode 0600).

## `acme workflows list`

List workflows in your account.

```
acme workflows list [--json]
```

Default: tab-separated table to stdout.
`--json`: full JSON output, suitable for piping to `jq`.

## `acme workflows get <id>`

Fetch a single workflow by id. Always emits JSON.

```
acme workflows get wf_abc123
```

## `acme workflows run <id>`

Trigger a workflow run. The command returns the run id + initial status (`queued`); it does NOT wait for the run to complete.

```
acme workflows run wf_abc123 --input '{"userId":"user_xyz"}'
```

Equivalent shortcut: `acme run wf_abc123 --input '...'`.

## `acme users me`

Show the authenticated user's profile. Useful for verifying that `acme login` worked.

```
acme users me
```

## Global flags

- `--version` — print CLI version + exit
- `--help` / `-h` — context-sensitive help for any command

## Environment variables

| Variable | Default | Effect |
|---|---|---|
| `ACME_BASE_URL` | `https://api.acmeworkflow.example/v1` | Override for staging or on-prem |
| `ACME_API_KEY` | (none) | Used as fallback if `~/.acme/credentials` doesn't exist; not stored automatically |

## Exit codes

- `0` — success
- `1` — generic error (network, parse, etc.)
- `2` — authentication missing/invalid (`acme login` needed)
- `4` — API returned 4xx (bad request, not found, etc.)
- `5` — API returned 5xx
