# Roxie CLI

Roxie CLI is an interactive shell with prompt `rx :)`.

## Download

Download the latest binary from:

- [https://github.com/rohitratannagar/roxie-cli/releases/latest](https://github.com/rohitratannagar/roxie-cli/releases/latest)

Choose the file for your OS:

- Windows: `roxie-cli_*_windows_amd64.zip` (or `windows_arm64.zip`)
- macOS: `roxie-cli_*_darwin_amd64.tar.gz` or `darwin_arm64.tar.gz`
- Linux: `roxie-cli_*_linux_amd64.tar.gz` or `linux_arm64.tar.gz`

## Install

### Windows

1. Extract the `.zip` file.
2. Move `roxie-cli.exe` to a stable folder, for example `C:\Tools\roxie-cli\`.
3. Add that folder to the system `Path`.
4. Open a new terminal and run:

```powershell
roxie-cli
```

### macOS / Linux

1. Extract the archive.
2. Make it executable.
3. Move it to a directory in `PATH`.

```bash
tar -xzf roxie-cli_*.tar.gz
chmod +x roxie-cli*
sudo mv roxie-cli* /usr/local/bin/roxie-cli
roxie-cli
```

## Configure In VS Code

### Windows

Add this in VS Code settings JSON:

```json
{
  "terminal.integrated.profiles.windows": {
    "Roxie CLI": {
      "path": "C:\\Tools\\roxie-cli\\roxie-cli.exe"
    }
  },
  "terminal.integrated.defaultProfile.windows": "Roxie CLI"
}
```

### macOS

```json
{
  "terminal.integrated.profiles.osx": {
    "Roxie CLI": {
      "path": "/usr/local/bin/roxie-cli"
    }
  },
  "terminal.integrated.defaultProfile.osx": "Roxie CLI"
}
```

### Linux

```json
{
  "terminal.integrated.profiles.linux": {
    "Roxie CLI": {
      "path": "/usr/local/bin/roxie-cli"
    }
  },
  "terminal.integrated.defaultProfile.linux": "Roxie CLI"
}
```

After saving settings, open a new terminal in VS Code.
