# Installation

## Homebrew (recommended)

```bash
brew install ozinkovskyi/tap/acme-cli
```

This installs the latest released binary + sets up shell completions.

## Binary download

1. Go to [Releases](https://github.com/ozinkovskyi/acme-cli/releases).
2. Download the asset matching your OS and CPU arch (`darwin-arm64`, `darwin-amd64`, `linux-amd64`, `linux-arm64`, `windows-amd64`).
3. Untar/unzip.
4. Move `acme` to a directory in your `PATH` (e.g. `/usr/local/bin`).
5. `chmod +x /usr/local/bin/acme`.

## From source

Requires Go 1.22+.

```bash
go install github.com/ozinkovskyi/acme-cli/cmd/acme@latest
```

Builds and installs to `$GOBIN` (usually `$HOME/go/bin`).

## Verify install

```bash
acme --version
```

## Shell completions

Cobra auto-generates completions:

```bash
# Bash
acme completion bash > /etc/bash_completion.d/acme

# Zsh
acme completion zsh > "${fpath[1]}/_acme"

# Fish
acme completion fish > ~/.config/fish/completions/acme.fish
```

## Credentials

`acme login --api-key $KEY` stores the key at `~/.acme/credentials` (mode 0600). On Windows, this is `%USERPROFILE%\.acme\credentials`.

Don't commit this file. It's `.gitignore`'d by default in most user configs but always verify.

## Output redaction

The CLI redacts the API key in error logs. The credentials file is mode 0600 so `ps` and friends never see it on the command line.
