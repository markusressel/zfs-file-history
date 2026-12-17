# Configuration

zfs-file-history needs no configuration file: without one, it uses the defaults below. A configuration file changes
how the files page shows files, which diff viewer it uses, and whether it continues the last session.

```yaml
restoreSession: true

diff:
  mode: external

fileBrowser:
  permissions: symbolic
  owner: name
  filterOnDirectoryChange: clear
```

Save it as `~/.config/zfs-file-history/zfs-file-history.yaml`, or give its path with `--config`. zfs-file-history
reads only the first file it finds, in this order:

1. `./zfs-file-history.yaml`, in the folder you start it in
2. `~/zfs-file-history.yaml`
3. `~/.config/zfs-file-history.yaml`
4. `~/.config/zfs-file-history/zfs-file-history.yaml`
5. `/etc/zfs-file-history/zfs-file-history.yaml`

The file may also end in `.yml`, `.json` or `.toml`. It is read at the start.

!!! warning "Mistakes in the file are not shown on the screen"
    If a value of `fileBrowser` or `profiling` is invalid, zfs-file-history quits right away without a message on
    the screen. The reason is only in its [log file](../reference/files.md#log-file). A file it can't parse is
    ignored without any message, not even in the log: the defaults are used.

The application also remembers settings you change in it, e.g. the columns of the lists: these are in the
[state file](../reference/files.md#state-file), not in the configuration.

## Options

### `restoreSession`

Whether to continue where you left off: the page, the folder, the focused list, and the selected dataset and pool. Default:
`true`.

zfs-file-history remembers one session, the last one. It continues it when you start zfs-file-history without a
path, in the same folder you started it in last time. With a path, or in another folder, it starts there without the
session. `--fresh` skips the session for a single run (see [Commands](../reference/cli.md)).

### `diff`

How the [history of a file](../guides/file-history.md) compares two versions in a diff viewer (`e`).

`mode`
:   `external` (the default) opens a diff viewer in the terminal with `e`. `internal` turns `e` off, and so does
    any other value. The changes are shown inside the application either way (with `/usr/bin/diff` installed).

`external`
:   The diff viewer to use instead of the one found automatically (see below). `path` is the program, `args` the arguments
    before the two files (default: none), and `wrapInPager: true` pipes the output of the program into `less -R`
    (default: `false`). zfs-file-history doesn't check that the program is installed: if it isn't, `e` shows
    nothing, and the error is only in the [log file](../reference/files.md#log-file).

```yaml
diff:
  mode: external
  external:
    path: delta
    args: ["--line-numbers"]
    wrapInPager: true
```

Without `external`, zfs-file-history takes the first of these that is installed: `nvim -d`, `kak -d`, `delta`,
`difft`, `deff`, `git diff --no-index`. If none is installed, `e` is not offered.

### `fileBrowser`

`permissions`
:   How the permissions of a file are shown: `symbolic` (`rwxr-xr-x`, the default) or `octal` (`0755`).

`owner`
:   How the owner and group of a file are shown: `name` (`root`, the default), `id` (`0`) or `both` (`0(root)`).

`filterOnDirectoryChange`
:   What happens to a filter (`/`) when you open another folder: `clear` (the default) removes it, `keep` applies it
    to the new folder as well.

### `profiling`

For developers: a web server with Go's profiler (pprof), to find out what is slow. It is off by default.
`host` and `port` are where the server listens, by default `localhost` and `6060`. Keep `localhost`: anyone who can
reach the server can read the profiles.

```yaml
profiling:
  enabled: false
  host: localhost
  port: 6060
```
