# Restore a file

Start zfs-file-history in the folder of the file, or open the folder in it:

```shell
zfs-file-history ~/projects/report
```

The files page shows the folder on the left and the snapshots of its dataset on the right. `→` opens a folder, `←`
goes up; `/` filters the list, e.g. `*.odt`.

## Find the version

Select the file. For the selected file, the column "vs now" of the snapshots on the right says whether its version
in each snapshot differs from the file now. In the snapshots (`⭾`), `v` shows only those in which the file changed.

`⭾` moves to the snapshots; select one, and the list on the left compares the folder with it (see
[How it works](../how-it-works.md#a-folder-compared-with-a-snapshot)). For a closer look at the versions and their
changes, `h` opens the [history of the file](file-history.md).

## Restore it

`ctrl+r` on the files restores the selected file from the selected snapshot, after asking, if the file is in the
snapshot and differs from it. On a folder, it asks whether to restore it with or without its content. `Enter` lists all
actions for it.

!!! warning
    The actions in this list run as soon as you choose them, without asking again: "Delete" deletes the file from
    the disk at once, and a restore replaces the file at once.

| Action | What it does |
|---|---|
| Restore file | Replace the file with its version in the snapshot |
| Restore directory recursively | Restore the folder and everything in it |
| Restore directory only | Restore the folder itself (its permissions and dates), without its content |
| Browse history / versions, Browse folder history | The [history of the file or folder](file-history.md) |
| Create Snapshot | A snapshot of the dataset now, before you change something |
| Delete | Delete the file or folder as it is now; the snapshots keep their copies |

In this list, the restore actions and the history of a file are offered when the file is in the snapshot, or when
it differs from it. That includes a file the snapshot doesn't have, which `ctrl+r` doesn't restore.

A file is restored to its place, with the permissions and dates of its version in the snapshot, and its owner and
group as far as you may set them (as a normal user, the file usually stays yours). It is first
copied next to the file and then renamed over it, so a restore that fails or that you cancel leaves the file as it
was. The file it replaces is gone, unless a snapshot has it. To keep it, choose "Create Snapshot" before restoring.

Restoring a folder recursively writes all files of the snapshot into it. Files that exist now but not in the
snapshot stay. If you cancel it, the files restored until then stay restored.

!!! warning "Restoring a file the snapshot doesn't have deletes it"
    A file marked <span class="zfh-ok">`+`</span> was created after the snapshot. Restoring it from that snapshot
    deletes the file, as the snapshot doesn't have it.

## A deleted file

A file deleted some time ago is still in the list, marked <span class="zfh-faulted">`-`</span>, as long as a snapshot
has it (see [How it works](../how-it-works.md#a-folder-compared-with-a-snapshot)). The column "Found in" names the
newest snapshot that has it; `ctrl+r` or "Restore file" in `Enter` restores that version, whichever snapshot is
selected.

The same works for a deleted folder: open it like any other folder to find a file in it.
