# Cmdscape CLI

Track your terminal activity with Cmdscape. The CLI captures the commands you
run in your shell, scrubs anything that looks like a credential, queues them
locally, and syncs them to the Cmdscape API — automatically, and even while
you're offline.

## Requirements

- macOS, Linux, or Windows
- [Node.js](https://nodejs.org) 16+ (for the npm install) **or** Go 1.21+ (to build from source)
- A Cmdscape account

## Install

### npm (recommended)

```bash
npm install -g cmdscape
```

The installer downloads the correct prebuilt binary for your OS/architecture.
If you prefer to supply your own `cmdscape` binary on `PATH`:

```bash
CMDSCAPE_SKIP_DOWNLOAD=1 npm install -g cmdscape
```

### Build from source

```bash
git clone https://github.com/devlpr-nitish/cmdscape-cli.git
cd cmdscape-cli
go build -o "$(go env GOPATH)/bin/cmdscape" .
```

Make sure `$(go env GOPATH)/bin` (usually `~/go/bin`) is on your `PATH`.

> Note: `go install .` names the binary `cmdscape-cli` (from the module path), so
> the explicit `-o .../cmdscape` form above is recommended.

### Build release binaries

To build the cross-platform binaries used for GitHub Releases (into `./dist`),
run the included script:

```bash
./build.sh
```

This produces `dist/cmdscape_<os>_<arch>` for macOS, Linux, and Windows
(amd64 and arm64).

### Prebuilt binaries

Grab the binary for your platform from the
[releases page](https://github.com/devlpr-nitish/cmdscape-cli/releases) and put it
somewhere on your `PATH`.

Verify the install:

```bash
cmdscape --version
```

## Get started

### 1. Log in

```bash
cmdscape login
```

You'll be prompted for your email/username and password. On success, the session
token is stored in your user config directory.

### 2. Initialize the shell integration

Logging in installs the shell integration automatically for **zsh** or **bash**.
If it wasn't installed (or you use a different machine/shell), run:

```bash
cmdscape init --write
```

To preview the snippet without changing anything:

```bash
cmdscape init zsh      # or: cmdscape init bash
```

The integration adds a hook to your shell rc file (`~/.zshrc` or `~/.bashrc`)
that reports each command to `cmdscape` after it finishes.

### 3. Reload your shell

```bash
source ~/.zshrc     # or: source ~/.bashrc
```

Or simply open a new terminal.

That's it — every command you run from now on is captured and synced
automatically. No further manual steps are required.

## How it works

- After each command, the shell hook calls `cmdscape record`, which stores the
  command in a local SQLite queue and immediately tries to upload it.
- A background sync agent (launchd on macOS, systemd user service on Linux,
  Task Scheduler on Windows) periodically drains the queue.
- If you're offline, commands stay queued and are uploaded automatically once
  you're back online.
- Text that looks like a password, API key, token, or private key is stripped
  before upload.

## Commands

| Command | Description |
| --- | --- |
| `cmdscape login` | Log in and install shell integration + background sync |
| `cmdscape init [zsh\|bash] [--write]` | Print or install the shell integration |
| `cmdscape sync` | Manually upload any queued commands |
| `cmdscape sync --watch` | Run the sync loop in the foreground |
| `cmdscape logout` | Revoke the session and remove integration/agent |

Global flag:

- `--api-url <url>` — API base URL (default `http://localhost:8080`, can also be
  set with `CMDSCAPE_API_URL`).

## Troubleshooting

- **Commands aren't being captured:** confirm `cmdscape` is on your `PATH`
  (`which cmdscape`), the hook is present in your rc file, and you've reloaded
  the shell or opened a new terminal.
- **Check what's queued:**
  ```bash
  cmdscape sync
  ```
- **Debug output:**
  ```bash
  CMDSCAPE_DEBUG=1 cmdscape sync
  ```

## Uninstall

```bash
cmdscape logout        # stops the sync agent and removes the shell hook
npm uninstall -g cmdscape
```
