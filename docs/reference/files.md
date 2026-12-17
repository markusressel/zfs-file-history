# Files

zfs-file-history reads and writes these files.

## Configuration file

`~/.config/zfs-file-history/zfs-file-history.yaml`, if you create one; read at the start. See
[Configuration](../configuration/index.md) for the other places it is searched and what it holds.

## State file

`$XDG_STATE_HOME/zfs-file-history/state.json`, by default `~/.local/state/zfs-file-history/state.json`.

What zfs-file-history remembers between runs: the columns, sort order and grouping of the lists, switches like dates
or relative times (`T`), the selected snapshot of each dataset, the collapsed datasets, whether you chose "Don't ask
again" when the sudoers rules were offered, and the last session. zfs-file-history writes it itself; several running
instances share it without losing the changes of the others. To reset all of them, quit zfs-file-history and delete
the file.

## Log file

`/tmp/zfs-file-history/zfs-file-history.log`

What zfs-file-history did and the errors it met, and with `--verbose` also its debug messages. All users of the system write into
this one file, and anyone can read it. Most systems empty `/tmp` when they start.

## Sudoers rules

`/etc/sudoers.d/zfs-file-history`, written by [`zfs-file-history setup`](cli.md#zfs-file-history-setup). See
[Permissions](../configuration/permissions.md#sudoers-rules).
