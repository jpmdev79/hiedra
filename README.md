# Kraken

Visual git client for local repositories, in the spirit of GitKraken.
Go + [Wails v2](https://wails.io) backend, Svelte 5 + TypeScript frontend.
All git operations shell out to the system `git` CLI.

## Usage

```sh
kraken [path-to-repo]      # defaults to the current directory
kraken -f [path-to-repo]   # stay attached to the terminal, logs on stderr
```

By default kraken detaches from the terminal (like `code .`) and writes its
output to `~/.cache/kraken/kraken.log`.

The view refreshes automatically when refs, HEAD or the index change
(e.g. after committing or checking out from a terminal).

## Development

Requirements (Debian/Ubuntu/WSL2): Go 1.25+, Node 20+, `wails` CLI and

```sh
sudo apt install build-essential pkg-config libgtk-3-dev libwebkit2gtk-4.1-dev
go install github.com/wailsapp/wails/v2/cmd/wails@latest
```

```sh
WAILS_DEV_ALLOWED_HOSTS=wails.localhost \
  wails dev -tags webkit2_41 -appargs ~/projects/some-repo  # live reload, also at http://localhost:34115
wails build -tags webkit2_41                              # -> build/bin/kraken
go test ./internal/...
go generate ./...   # after adding/changing exported Session methods
```

Each open repository (tab) is a `Session`; `app_bind_gen.go` is generated
from its exported methods so every bound call takes the tab id first.
Tabs and recent repositories are saved in `~/.config/kraken/state.json`.

## Layout

| Path | Purpose |
|---|---|
| `main.go`, `app.go` | entry point; tabs, recent repos, persisted state |
| `session*.go` | one open repository: everything the UI can do with it |
| `internal/genbind` | generates `app_bind_gen.go` (tab-id wrappers for Wails) |
| `internal/git` | wrapper over the git CLI (log, refs, show, diff) |
| `internal/graph` | lane layout of the commit graph (pure, unit tested) |
| `internal/watch` | fsnotify watcher on `.git` with debounce |
| `frontend/src` | Svelte UI: `GraphView`, `GraphCell`, `CommitDetail`, `DiffView` |

## Roadmap

1. ~~MVP (read-only)~~: commit graph, commit detail, unified diff, auto-refresh
2. ~~Command console~~: every git command shown, copyable, with output
3. ~~Working tree~~: WIP row, stage/unstage files and hunks, discard, commit/amend
4. ~~Branches~~: side panel, checkout, create/rename/delete, merge, rebase, 3-pane conflict editor
5. ~~Remotes~~: fetch, pull (ff-only / rebase / merge), push, publish — always confirmed
6. ~~Stash, cherry-pick, revert, tags, reset~~
7. ~~Polish~~: tabs and recent repos, search (Ctrl+F), hide remote branches, resizable panes, side-by-side diff
8. ~~Git config editor~~: identity, remotes, credentials/editor/line endings (global and per repo, explained), plus every key in an advanced table
