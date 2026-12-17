# Damaged files

When ZFS reads a block whose checksum doesn't match, and there is no good copy to repair it from, the file the
block belongs to is damaged: a data error. `zpool status` counts them; only root may list the files.

With the [rule for damaged files](../configuration/permissions.md#sudoers-rules), zfs-file-history lists them, and
marks them on the files page: a damaged file has "damaged" behind its name, a folder the number of damaged files
inside it, and the snapshots have a column "Damaged". An alert comes up for a pool with data errors; a click on it, or
"Damaged files" in the command menu (`:`), lists the files. `Enter` shows the selected file on the files page, with
its snapshot selected if the damage is in a snapshot. Without the rule, the list says that only root may list the
files, and `s` offers to install the rule.

Because sudo logs each call, zfs-file-history reads the list only while a pool reports data errors: right away when
the number of errors changes; after a change of the snapshots or `F5` at most once a minute.

## Objects without a path

Some damaged blocks belong to a file ZFS has no path for, e.g. a file that was deleted but is still in a snapshot.
ZFS lists them as `<dataset>:<0x…>`, the number of the object. The inode number of a file is its object number, so
`f` searches the snapshots of the mounted datasets for files with these inode numbers, newest snapshot first, without
reading the files themselves. ZFS reuses object numbers, so a file found this way is likely, but not certainly, the
damaged one.

## After a repair

Restore a damaged file from a backup, or from a snapshot that doesn't list it as damaged, e.g. one taken before the
damage (without `head_errlog`, a snapshot may share the damaged block without being listed, see the note below). A snapshot that still has the damaged file keeps its damaged blocks until the snapshot is destroyed, and ZFS
keeps listing the error as long as it does.

The restored file is written to new blocks, but ZFS still lists the error until the errors are cleared (`zpool
clear`, see [Pools](pools.md#actions)) and two scrubs have run.

!!! note
    On pools without the feature `head_errlog`, an error is listed only for the dataset or snapshot whose read
    failed, not for every snapshot that shares the damaged block. The list of damaged files says how to enable it;
    see [Enable single features](pools.md#enable-single-features).
