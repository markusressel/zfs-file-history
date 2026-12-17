# Commands

## zfs-file-history

```shell
zfs-file-history [flags] [path]
```

Starts the application in the folder `path`, or in the current folder without one. Without a path, in the folder you
started it in last time, it continues the last session (see [`restoreSession`](../configuration/index.md#restoresession)).

| Flag | What it does |
|---|---|
| `--fresh` | Start in the path or the current folder, without continuing the last session |
| `-c`, `--config <file>` | Read this configuration file instead of searching for one (see [Configuration](../configuration/index.md)) |
| `-v`, `--verbose` | Write debug messages to the [log file](files.md#log-file); with `version`, more output (see below) |
| `--no-color` | No colors in what it prints outside the application, e.g. errors and the output of `version` |
| `--no-style` | No colors or other styles in what it prints outside the application |
| `-h`, `--help` | The help of the command |

## zfs-file-history setup

```shell
sudo zfs-file-history setup [--events] [--data-errors] [--history] [--smart] [--pool-actions]
```

Installs the sudoers rules that allow your user to run the `zpool` and `smartctl` commands zfs-file-history needs
root for. It has to run with sudo: it gives the rules to the user who ran sudo. It refuses to run without sudo, even in a root shell: it needs to know
which user ran sudo. With flags, it adds the rules of the flags without asking. Without flags, it asks for each rule
that is not allowed yet; without a terminal, e.g. in a script, it asks nothing and adds the rules that only read
(the one for disk health only if smartctl is installed).
See [Permissions](../configuration/permissions.md#sudoers-rules) for what each rule allows; the rule for pool actions
includes `zpool upgrade`, which cannot be undone.

| Flag | Allows |
|---|---|
| `--events` | Live updates: `zpool events -v -f` |
| `--data-errors` | Damaged files: `zpool status -p -v` |
| `--history` | Pool history: `zpool history -il <pool>`, for any pool |
| `--smart` | Disk health: `smartctl -j -i -H -A -n standby -- /dev/*` |
| `--pool-actions` | Pool actions: `zpool scrub`, `trim`, `clear` and `upgrade` |

## zfs-file-history version

```shell
zfs-file-history version [-l|--long] [-v|--verbose]
```

Prints the version, e.g. `2.10.0`. `-l` or `--long` adds the commit, `-v` or `--verbose` the commit and the date of
the build.

## zfs-file-history completion

```shell
zfs-file-history completion bash|zsh|fish|powershell
```

Prints the script that completes the commands and flags in your shell. `zfs-file-history completion bash --help`
says how to load it.
