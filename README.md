# acme-cli

Command-line interface for the Acme Workflow platform. Built for power users who want to trigger workflows from scripts, CI pipelines, or ad-hoc ops sessions.

## Install

### Homebrew (macOS / Linux)

```bash
brew install ozinkovskyi/tap/acme-cli
```

### Binary release

Download from [Releases](https://github.com/ozinkovskyi/acme-cli/releases). One static binary per OS/arch.

### From source

```bash
go install github.com/ozinkovskyi/acme-cli/cmd/acme@latest
```

## Quickstart

```bash
acme login --api-key $ACME_API_KEY
acme workflows list
acme workflows run wf_abc123 --input '{"userId":"user_xyz"}'
```

## Docs

- [Installation](./docs/installation.md)
- [Command reference](./docs/command-reference.md)
- [Scripting examples](./docs/scripting.md)

Full platform docs: [acme-docs](https://github.com/ozinkovskyi/acme-docs)
