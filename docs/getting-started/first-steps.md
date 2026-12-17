# First steps

This page walks through the first start: the permissions it asks for, the files page, and restoring a file. It
assumes a dataset with a few snapshots, e.g. `/home`.

## Start it

Start zfs-file-history in a folder on a ZFS dataset:

```shell
cd ~/projects
zfs-file-history
```

At the start, a dialog offers to allow the commands it needs root for: live updates, the damaged files and the
history of the pools (commands of `zpool`), and the SMART values of the disks (`smartctl`). Each one is a sudoers
rule for exactly one command (see [Permissions](../configuration/permissions.md#sudoers-rules)). The rules that only
read are checked already. It also offers the rule for pool actions, not checked: it includes `zpool upgrade`, which
cannot be undone (see [Permissions](../configuration/permissions.md#sudoers-rules)). Choose "Allow checked", and it runs its setup with sudo, which asks for your password once.
Or choose "Don't ask again": everything else works without them.

## The files page

![The files page: a folder on the left, its snapshots on the right](https://raw.githubusercontent.com/markusressel/zfs-file-history/main/screenshots/demo-files.gif)

The files page shows the folder on the left and the snapshots of its dataset on the right, newest first. The first
time, the newest snapshot is selected; later the one you selected before, also after a restart. Each file is marked by how it differs from its version there:
<span class="zfh-ok">`+`</span> added since, <span class="zfh-degraded">`≠`</span> modified,
<span class="zfh-faulted">`-`</span> deleted. The marks are explained in
[How it works](../how-it-works.md#a-folder-compared-with-a-snapshot).

- `↑` and `↓` select a file, `→` opens a folder, `←` goes up.
- `⭾` moves to the snapshots; select another one, and the files are compared with it.
- `/` filters the list, e.g. `*.txt`; `Esc` clears the filter.

The bar at the bottom shows the keys of the list you are in. `:` opens the command menu with all commands; type to
search it, e.g. "restore".

## Restore a file

1. Select a file marked <span class="zfh-degraded">`≠`</span>: it changed since the selected snapshot.
2. Optional: `h` opens its history, the snapshots in which it changed and what changed. `Esc` closes it. You can
   also restore a version from there, see [The history of a file](../guides/file-history.md).
3. `⭾` to the snapshots. The column "vs now" says whether the file in each snapshot differs from the file now, and
   `v` shows only the snapshots in which it changed. Select the one with the version you want.
4. `⭾` back to the files: `ctrl+r` restores the file from that snapshot, after asking.

The file is back as it was in the snapshot. The version you had is replaced: if you may still need it, create a
snapshot first (`Enter` on a snapshot, "Create Snapshot"). See [Restore a file](../guides/restore.md) for folders and files deleted
long ago.

## The other pages

`2` shows the datasets, `3` the pools, `4` the disks, `1` the files again. A bar below the header shows a running
scrub or another operation on a pool on every page, and an alert comes up when a pool or a disk has a problem.

`ctrl+q` quits. You can also give the folder as an argument: `zfs-file-history ~/projects/report`. Started again
without one, in the folder you started it in last time, it continues where you left off; `--fresh` starts over.
