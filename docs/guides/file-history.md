# The history of a file

`h` on a file opens its history: the snapshots in which the file changed, newest first, and what changed. Snapshots
in which it stayed the same are left out, so a file that changed three times in a year of daily snapshots has four
versions: the first one and its three changes.

Next to the versions, the history shows how the selected version differs: its size, permissions and date, and the
lines that changed, as a diff (`-` removed, `+` added). `d` switches what it is compared with:

- **vs. now** (the default): the version in the snapshot against the file as it is now. "What would a restore
  change?"
- **vs. previous version**: the version against the one before it. "What changed in this version?"

`⭾` moves between the versions and the diff, e.g. to scroll a long diff. `c` copies the diff. For binary files, the diff only
says that they differ.

`h` in the list of snapshots opens the history of the selected file, starting at the highlighted snapshot.

## Restore a version

`Enter` restores the selected version, after asking. If the file didn't exist yet in the selected snapshot (the
oldest entry of a file created later), restoring it deletes the file as it is now. See
[Restore a file](restore.md#restore-it) for how a file is restored.

## Compare in a diff viewer

`e` shows the selected version and the one it is compared with (`d`) in a diff viewer in the terminal, e.g. `delta` or `nvim -d`; zfs-file-history waits until
you close it. `e` is offered when one of these is installed: `nvim`, `kak`, `delta`, `difft`, `deff`, `git`. The
option [`diff`](../configuration/index.md#diff) chooses another viewer, or turns `e` off.

## The history of a folder

`h` on a folder, or on the header row of the files, opens the history of the folder: the snapshots in which its entries
changed, with the number of entries and their size over time.

The entries that changed in the selected snapshot are listed with their size before and after:
<span class="zfh-ok">`+`</span> added, <span class="zfh-faulted">`−`</span> deleted,
<span class="zfh-degraded">`~`</span> modified (the files page marks a modified entry with `≠`). `d` switches
between two comparisons:

- **vs. previous snapshot**: what changed in this snapshot.
- **since snapshot (vs. now)**: what changed since this snapshot.

`⭾` switches between the snapshots and the entries. On an entry, `Enter` restores it, if it is in the snapshot, and `h` opens its
history; on a snapshot, `Enter` restores the whole folder, with or without its content. Both ask first.
