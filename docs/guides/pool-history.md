# The history of a pool

ZFS logs every command that changed a pool, its datasets or its snapshots, with the time and the user. It also logs
what it did by itself, e.g. a scrub. `h` on the pools page shows the history of the selected pool. `h` on the
datasets page shows the history of the selected dataset with its children and snapshots.

Only root may read this history (`zpool history -il`), so `h` is only offered with the
[rule for the pool history](../configuration/permissions.md#sudoers-rules) (or as root).

## Groups

The history opens in a dialog, in groups, newest first:

- A scrub, a resilver or a TRIM, from its start to its end.
- A command with the events ZFS logged for it, e.g. `zfs destroy -r` with each snapshot it destroyed.
- The commands one user ran less than a minute apart, e.g. a backup tool that creates snapshots of many datasets.

`Enter`, `+` and `-` expand and collapse a group, `*` all of them.

`b` switches from the groups to a list of all records, one per row, and back. That list is sorted like the groups:
newest first, unless you sort it by another column. In it, `i` shows or hides the events ZFS logged by itself. For a
pool they are hidden at first, for a dataset they are shown at first: a command like `zfs snapshot -r` names only the
dataset it was given, the events name each dataset it changed.

`/` filters both views.

## Large histories

A pool that exists for years may have millions of records; `zpool` takes tens of seconds to print them. While the
history is read, the dialog shows how far it got.

When you open the history again, the dialog shows what was read before right away, reads the history again
in the background, and adds what is new. Events that ZFS logs are added as they happen, also while the dialog
is closed (with the [live updates](../configuration/permissions.md#sudoers-rules) allowed). Commands run in the
meantime show up the next time you open the history.
