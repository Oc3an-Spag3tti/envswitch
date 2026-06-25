# envswitch

Simple environment file switcher for Go projects.

## Overview

envswitch helps you manage multiple `.env.*` variants in a project by switching the active `.env` file and keeping backups.

## Install

From the project root:

```powershell
cd /path/to/envswitch
go build -o envswitch ./cmd
```

## Usage

Run the tool from the repository root where your `.env.*` files are stored.

```powershell
./envswitch dev                # switch to .env.dev
./envswitch list               # list all envs
./envswitch current            # show active env
./envswitch info dev           # show details for env dev
./envswitch diff dev prod      # compare dev and prod
./envswitch backup list        # list saved backups
./envswitch backup restore     # restore the most recent backup
./envswitch backup clean       # remove backups older than 30 days
```

As an alternative, `switch` is explicit:

```powershell
./envswitch switch dev
```

## Commands

- `switch <env>` — Switch active environment to `.env.<env>`
- `list` — List available `.env.*` files
- `current` — Show currently active environment
- `info <env>` — Show metadata and preview for environment
- `diff <env1> <env2>` — Compare two environment files
- `backup list` — List saved backups
- `backup restore` — Restore the most recent backup
- `backup clean` — Clean old backups (default 30 days)

## Project layout

- `cmd/main.go` — CLI entry point
- `internal/config` — Environment discovery and metadata
- `internal/switcher` — Switch, backup, restore, diff logic
- `internal/ui` — Output formatting and user messages
- `tests` — Integration test(s)

## GitHub Actions

A release workflow is configured in `.github/workflows/release.yml`.
It builds the binary when you push a tag matching `v*`.

## Notes

Run the binary from the folder containing your `.env` files, otherwise it will look in the current working directory.
