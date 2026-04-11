# Roxie CLI

Roxie CLI is a small interactive shell written in Go.
It starts a REPL and lets you run files or commands from one prompt.

## Requirements

- Go 1.26+

## Run Locally

```bash
go run .
```

You should see:

```text
Welcome to the Roxie CLI!
<<
```

## Build

```bash
go build -o roxie-cli
./roxie-cli
```

## Commands

- `help` - show all available commands
- `help <command>` - show one command description
- `run <file-or-command> [args...]` - run a supported file or a system command
- `fetch <url-or-endpoint> [--refresh]` - fetch API/web response with local cache
- `clear` - clear the terminal screen
- `exit` - quit the CLI

## `run` Behavior

`run` checks whether the first argument is a file path:

- If it is a file, Roxie chooses how to execute it by extension.
- If it is not a file path, Roxie treats it as a command in your PATH.

Supported file extensions:

- `.py` -> `python3`
- `.js` -> `node`
- `.ts` -> `ts-node`
- `.rb` -> `ruby`
- `.php` -> `php`
- `.pl` -> `perl`
- `.sh` -> `bash`
- `.go` -> `go run`
- `.java` -> `java` (source-file mode, Java 11+)
- `.swift` -> `swift`
- `.c` -> compile with `gcc`, then run
- `.cpp`, `.cc`, `.cxx` -> compile with `g++`, then run
- `.rs` -> compile with `rustc`, then run

If a file has executable permissions, Roxie runs it directly.

## `fetch` Behavior

`fetch` performs an HTTP GET request and caches the response locally.

- Remote internet examples:
  - `fetch https://api.github.com`
  - `fetch api.github.com` (auto-expands to `https://api.github.com`)
- Local API examples:
  - `fetch http://localhost:3000/health`
  - `fetch localhost:3000/health`
  - `fetch /health` (uses `ROXIE_LOCAL_API_BASE` or defaults to `http://localhost:8080`)

Cache details:

- Cache location: `.roxie-cache/fetch/`
- Cache key: URL hash
- Default TTL: 5 minutes
- Use `--refresh` to bypass cache and fetch fresh data

## Example Session

```text
<< help
<< run hello.py
<< run echo "hi from roxie"
<< clear
<< exit
```
