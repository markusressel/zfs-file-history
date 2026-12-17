# How it works

## Snapshots are folders

A ZFS snapshot is a copy of a dataset, frozen at the time it was taken. ZFS shows each snapshot as a folder below the
hidden folder `.zfs/snapshot` at the root of the dataset, even where `ls -a` doesn't list `.zfs`:

```text
/home/alice/notes.txt                                  # the file now
/home/.zfs/snapshot/daily-2026-12-01/alice/notes.txt   # in the snapshot daily-2026-12-01
```

`/home` is the dataset here, mounted at `/home`. zfs-file-history reads these folders to show the versions of a file;
it needs no permission for that beyond reading the file itself. To restore a version, it copies the file from the
snapshot back to its place.

## A folder compared with a snapshot

The files page shows a folder as it is now, next to the snapshots of its dataset. The selected snapshot is
what the folder is compared with: each entry is marked by how it differs from its version in that snapshot. The first
time, the newest snapshot is selected; later the one you selected before, also after a restart.

| Mark | Means |
|---|---|
| <span class="zfh-ok">`+`</span> | Added: it exists now, but not in the snapshot |
| <span class="zfh-faulted">`-`</span> | Deleted: it exists in the snapshot, but not any more |
| <span class="zfh-degraded">`≠`</span> | Modified: its size, date, permissions or type differ |
| `=` | Equal |

zfs-file-history compares what `ls -l` shows about a file (size, date, permissions, type), not its content: a file with the same size and date
counts as equal. This takes no time, also for large files.

The list also shows the files that exist neither now nor in the selected snapshot, but in older or newer ones, e.g. a
file deleted months ago that the newest snapshot doesn't have either. They are marked `-` like deleted files; the
column "Found in", shown while they are listed, names the newest snapshot that has them. zfs-file-history searches all
snapshots for them in the background; the bottom of the list shows how far it got. `a` hides them and shows them
again.

## The history of a file

The history of a file lists the snapshots in which it changed, newest first, and the changes of each version as a
diff, like `git log -p`. Snapshots in which it didn't change are left out. See
[The history of a file](guides/file-history.md).

## Four pages

`1` to `4` switch between the pages; each one shows the same header and, below it, the
operations running on the pools (e.g. a scrub) and the alerts.

Files
:   A folder and the snapshots of its dataset, see [Restore a file](guides/restore.md).

Datasets
:   All datasets as a tree, their space, properties and permissions, see [Datasets](guides/datasets.md).

Pools
:   The health of the pools and their devices, and actions like a scrub, see [Pools](guides/pools.md).

Disks
:   The temperature and SMART health of the disks of the pools, see [Disks](guides/disks.md).

## Up to date

zfs-file-history follows the events of ZFS (`zpool events`): a snapshot created by another program, a finished scrub
or a failing disk shows up right away. Only root may follow them, so this needs a sudoers
rule, a line in `/etc/sudoers.d` that lets your user run this one command as root: the
[rule for live updates](configuration/permissions.md#sudoers-rules). Without it, new snapshots show up after `F5`;
the status of the pools is still read every minute.

## Permissions

zfs-file-history runs as your user. Operations that need more say so and offer one of three ways: a permission ZFS can delegate to your user, a
sudoers rule for a command of `zpool` or `smartctl`, or your password once. In the background it runs sudo only with
`-n`, which never asks for a password: such a command fails unless a rule allows it. See [Permissions](configuration/permissions.md).

## Nothing lost by accident

Destroying a dataset or a pool and rolling back a dataset lose data for good. zfs-file-history first lists what
would be lost, without changing anything. You confirm by typing the name of the dataset or pool. For a pool, and for a dataset with children or snapshots, you
first check a box that says so. Right before it runs, zfs-file-history checks that nothing changed in the meantime.
These actions have no key of their own: they are only in the list of actions that `Enter` opens on the datasets or
pools page, and in the command menu (`:`).

Destroying snapshots also checks what would be lost first, and asks before it destroys them. Snapshots are confirmed by a question, not by typing a name, so destroying them has a key
of its own (`d`, see [Snapshots](guides/snapshots.md#destroy)).
