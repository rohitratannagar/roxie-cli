# Roxie CLI

Roxie CLI is an interactive shell written in Go.
It now behaves like a normal CLI shell, so you can run built-ins and also execute regular system commands directly (similar flow to zsh/PowerShell usage in an IDE terminal).

## Requirements

- Go 1.26+

## Binary Releases (Internet Distribution)

This project includes automated release files so other people can download binaries without installing Go.

- GoReleaser config: `.goreleaser.yml`
- GitHub Actions workflow: `.github/workflows/release.yml`

Supported release targets:

- macOS: `amd64`, `arm64`
- Linux: `amd64`, `arm64`
- Windows: `amd64`, `arm64`

How to publish a release:

```bash
git tag v0.1.0
git push origin v0.1.0
```

After tag push, GitHub Actions will:

- build binaries for all targets
- package archives
- generate `checksums.txt`
- create a GitHub Release with attached artifacts

For detailed release docs, see `docs/releasing.md`.

## Run Locally

```bash
go run .
```

You should see:

```text
Welcome to the Roxie CLI!
rx :)
```

## Build

```bash
go build -o roxie-cli
./roxie-cli
```

## Use As IDE Terminal Shell

Build Roxie CLI, then point your IDE integrated terminal shell path to the built binary.

For example:

```bash
go build -o roxie-cli
```

Then set terminal shell path to the absolute path of `roxie-cli`.

## Commands

- `help` - show all available commands
- `help <command>` - show one command description
- `cd [directory]` - change current directory
- `pwd` - print current directory
- `run <file-or-command> [args...]` - run a supported file or a system command
- `fetch <url-or-endpoint> [--refresh]` - fetch API/web response with local cache
- `clear` - clear the terminal screen
- `exit` - quit the CLI

Any input that is not a built-in command is executed by your system shell.
Examples:

- `ls -la`
- `git status`
- `echo "hello" | wc -c`

## Colors

Roxie uses ANSI colors for the welcome message and prompt when the terminal supports it.

- To disable colors for any session:
  - `NO_COLOR=1 roxie-cli`
- Prompt style stays `rx :)` (with colors when enabled).

## Non-Interactive Mode

Run a single command and exit:

```bash
./roxie-cli -c "echo hi from roxie"
```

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
rx :) help
rx :) cd ..
rx :) ls
rx :) run hello.py
rx :) fetch https://api.github.com
rx :) exit
```
