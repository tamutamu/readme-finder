# README Finder

**English** | [日本語](./README.ja.md)

> A fast, dependency-light terminal UI that discovers `# Overview` sections across every `README.md` in your workspace and lets you fuzzy-jump straight into the directory you were looking for.

[![Go Version](https://img.shields.io/badge/go-1.24%2B-00ADD8?logo=go&logoColor=white)](https://go.dev/dl/)
[![License: MIT](https://img.shields.io/badge/license-MIT-green.svg)](./LICENSE)
[![Platform](https://img.shields.io/badge/platform-macOS%20%7C%20Linux%20%7C%20Windows-lightgrey.svg)](#requirements)
[![Built with Bubble Tea](https://img.shields.io/badge/TUI-Bubble%20Tea-ff69b4.svg)](https://github.com/charmbracelet/bubbletea)

# Overview

`readme-finder` walks the current directory tree, extracts the `# Overview` section from each `README.md`, and presents them in an interactive, incremental search UI. Pick an entry and your shell is left ready to `cd` into that directory — no copy-pasting paths. This very section is what the tool would index for this repository — the project eats its own dog food.

## Table of Contents

- [Why](#why)
- [Features](#features)
- [Demo](#demo)
- [Requirements](#requirements)
- [Installation](#installation)
- [Shell Integration](#shell-integration)
- [Usage](#usage)
- [How It Works](#how-it-works)
- [The `# Overview` Convention](#the--overview-convention)
- [Configuration](#configuration)
- [Project Structure](#project-structure)
- [Development](#development)
- [Contributing](#contributing)
- [License](#license)

## Why

In a monorepo or a directory full of projects, the fastest way to remember "what lives where" is the one-paragraph summary at the top of each `README.md`. `readme-finder` turns those scattered summaries into a single, searchable index and removes the friction of navigating between directories.

## Features

- **Recursive discovery** — Scans the current directory tree for every `README.md` (case-insensitive), skipping hidden directories and noise such as `node_modules` and `dist`.
- **`# Overview` extraction** — Pulls only the `# Overview` section from each file, so the search index stays focused and signal-rich. A single file may contribute multiple overviews.
- **Incremental fuzzy search** — Type to filter across both the file path and the overview text in real time, with matched substrings highlighted and results ranked by relevance.
- **Jump, don't copy** — On selection the tool emits a `cd` command; the bundled shell function runs it so you land in the target directory immediately.
- **Fast & self-contained** — A single statically-linked Go binary. No runtime, no interpreter, minimal dependencies.
- **Cross-platform build** — Builds on macOS, Linux, and Windows.

## Demo

```text
 README Finder

 Found 12 Overview(s).

 PATH                          OVERVIEW
 Search Overviews: logger
 > internal/log/README.md      Structured, leveled logging with zero-allocation hot path...
   pkg/audit/README.md         Audit-log writer that fans out to multiple sinks...

 ↑↓ or Ctrl+P / Ctrl+N navigate  ·  Ctrl+U clear  ·  Ctrl+W delete word  ·  Enter select
```

## Requirements

- **Go 1.24 or later** (only to build from source)
- A **POSIX shell** (`bash` or `zsh`) **or PowerShell 5.1+** for the `cd` integration. The binary itself runs anywhere; the shell hook relies on shell evaluation to change the parent process's directory.

## Installation

### From source (recommended)

```bash
git clone https://github.com/tamutamu/readme-finder-go.git
cd readme-finder-go
go build -o bin/readme-finder ./cmd/readme-finder
```

Or, if you have [`just`](https://github.com/casey/just) installed:

```bash
just build      # produces ./bin/readme-finder
just install    # build + go install into your GOBIN
```

### With `go install`

```bash
go install github.com/tamutamu/readme-finder-go/cmd/readme-finder@latest
```

Make sure your `GOBIN` (usually `$(go env GOPATH)/bin`) is on your `PATH`.

## Shell Integration

`readme-finder` cannot change the parent shell's directory by itself — no process can. Instead it prints a `cd` command that a small shell function evaluates.

### bash / zsh

Add this line to your shell config (`~/.zshrc` or `~/.bashrc`):

```bash
eval "$(readme-finder --setup)"
```

This defines an `rfd` function:

```bash
rfd() {
  local output=$(readme-finder --print </dev/tty)
  if [[ -n "$output" ]]; then
    eval "$output"
  fi
}
```

Reload your shell (or open a new terminal) and you're ready.

### PowerShell

Use `--setup-pwsh` to generate the PowerShell function. Add this line to your PowerShell profile (`$PROFILE`):

```powershell
Invoke-Expression (readme-finder --setup-pwsh)
```

This defines an `rfd` function:

```powershell
function rfd {
    $output = readme-finder --print
    if ($output) {
        Invoke-Expression $output
    }
}
```

Open your profile with `notepad $PROFILE` or `code $PROFILE`, add the line above, then reload:

```powershell
. $PROFILE
```

> **Note:** PowerShell command substitution (`$( )`) does not disconnect stdin from the terminal, so no `/dev/tty` redirect is needed.

## Usage

1. Run `rfd` from anywhere and press **Enter**.
2. The interactive list of discovered overviews appears.
3. Start typing to filter; results update as you type.
4. Move the cursor to the directory you want and press **Enter**.
5. Your shell `cd`s into the selected directory automatically.

### Key bindings

| Key | Action |
| --- | --- |
| `↑` / `Ctrl+P` | Move cursor up |
| `↓` / `Ctrl+N` | Move cursor down |
| *type* | Filter the list incrementally |
| `Ctrl+W` | Delete the last search word |
| `Ctrl+U` | Clear the whole query |
| `Enter` | Select the highlighted entry |
| `Esc` / `Ctrl+C` | Cancel without changing directory |

### Command-line flags

| Flag | Description |
| --- | --- |
| `--setup` | Print the `rfd` function for bash/zsh (for use with `eval`). |
| `--setup-pwsh` | Print the `rfd` function for PowerShell (for use with `Invoke-Expression`). |
| `--print` | Run the picker and print only the `cd` command (used internally by `rfd`). |

Running the binary with no flags launches the picker and prints a `cd` command followed by a newline.

## How It Works

1. **Crawl** — Starting from the current working directory, `readme-finder` walks the tree, collecting files named `README.md`. Hidden directories (those beginning with `.`) and configured skip directories (`node_modules`, `dist`) are pruned.
2. **Parse** — Each file is scanned for `# Overview` headings. The text between an `# Overview` heading and the next heading is captured, whitespace-flattened, and truncated to a summary.
3. **Search** — Your query is split into tokens; every token must match somewhere in the path or summary. Matches are ranked so earlier, path-level hits surface first, and matched ranges are highlighted in the UI.
4. **Select & emit** — The chosen entry's directory is printed as a `cd` command, which the `rfd` shell function evaluates.

## The `# Overview` Convention

`readme-finder` only indexes content under a level-1 `# Overview` heading. To make a directory discoverable, add a section like this to its `README.md`:

```markdown
# My Service

# Overview
Handles inbound webhooks, validates signatures, and enqueues jobs
for the worker pool. Owns the `/hooks` HTTP surface.

## Details
...
```

Matching rules:

- The heading must be **level 1** (`# Overview`) — `## Overview` is ignored.
- Matching is **case-insensitive** (`# overview`, `# OVERVIEW` all work).
- Up to three leading spaces and an optional closing `#` sequence are tolerated.
- Capture ends at the next heading of any level.

## Configuration

Defaults live in [`internal/config/config.go`](./internal/config/config.go):

| Setting | Default | Meaning |
| --- | --- | --- |
| `SkipDirNames` | `node_modules`, `dist` | Directory names pruned during the crawl. |
| `SummaryMaxLength` | `240` | Maximum length (in runes) of each overview summary. |
| `PageSize` | `10` | Number of rows shown per page in the picker. |

## Project Structure

```text
.
├── cmd/readme-finder/      # main entry point
└── internal/
    ├── app/                # CLI wiring, flag parsing, orchestration
    ├── config/             # default configuration
    ├── crawler/            # recursive README.md discovery
    ├── domain/             # core types (SearchItem, Match)
    ├── parser/             # # Overview section extraction
    ├── search/             # tokenized, ranked substring search
    └── ui/                 # Bubble Tea interactive picker
```

The codebase follows a clean, layered design: pure domain types at the center, with crawling, parsing, search, and presentation as independent, individually-tested packages.

## Development

This project uses [`just`](https://github.com/casey/just) as a task runner.

| Command | Description |
| --- | --- |
| `just build` | Compile the binary into `./bin`. |
| `just run` | Run the application via `go run`. |
| `just test` | Run all tests (`go test -v ./...`). |
| `just fmt` | Format the code (`go fmt`). |
| `just vet` | Run static analysis (`go vet`). |
| `just install` | Build and `go install` into `GOBIN`. |
| `just clean` | Remove build artifacts. |

Without `just`, the equivalent Go commands work directly:

```bash
go test ./...
go vet ./...
go build ./cmd/readme-finder
```

The core packages (`crawler`, `parser`, `search`, `ui`, `app`) ship with table-driven unit tests.

## Contributing

Contributions are welcome! To get started:

1. Fork the repository and create a feature branch.
2. Make your change, keeping it covered by tests where practical.
3. Run `just fmt`, `just vet`, and `just test` before opening a PR.
4. Open a pull request describing the change and its motivation.

Bug reports and feature requests are equally welcome via GitHub Issues.

## License

Released under the [MIT License](./LICENSE).
