# Snapshots

The snapshots of a dataset are listed on the files page, next to the files, and next to the datasets on the datasets
page. Each one shows when it was created and whether it is held (protected from being destroyed, see
[Hold and release](#hold-and-release)); on the datasets page also how much space it uses. On the files page, two
columns are about the selected file or folder: "vs now" says whether it differs in this snapshot from now, "Change"
whether it differs from the snapshot before.

`Enter` lists the actions for the highlighted snapshot. `Space` marks several snapshots (`shift+↑` and `shift+↓` a
range); `Enter` then lists the actions for all marked ones.

## Create a snapshot

"Create snapshot" in the actions of a snapshot, a file or a dataset takes a snapshot of the dataset now. It is named
`zfh-<date>-<time>`, e.g. `zfh-2026-12-17-143005`. On the datasets page, "Create snapshot (recursive)" takes a
snapshot of the dataset and all its children at once (`zfs snapshot -r`).

Creating a snapshot needs the [permissions](../configuration/permissions.md#delegated-permissions) `snapshot` and
`mount` on the dataset.

## Hold and release

A hold protects a snapshot from being destroyed, e.g. by a tool that destroys old snapshots, until it is released.
"Hold" adds the hold `zfs-file-history` (`zfs hold`), "Release hold" removes it; holds of other tools stay. A held
snapshot shows `🔒` in front of its name.

## Clone

"Clone" creates a new dataset from the snapshot (`zfs clone`), e.g. to look at an old state of a dataset next to
the current one. It asks for the name of the new dataset.

## Destroy

"Destroy", `d` or `Delete` destroys only the highlighted snapshot, even while others are marked; "Destroy all" in the
actions of the marked snapshots destroys them all. Destroying snapshots has a key because it is confirmed by a question, not
by typing a name. zfs-file-history first checks what would happen, without
changing anything (`zfs destroy` with a dry run): held snapshots can't be destroyed, and the space freed is listed.
It asks before it destroys them.

"Destroy (recursive)" also destroys the snapshots of the same name of all child datasets (`zfs destroy -r`). The
confirmation lists everything it destroys (the first 10, and how many more).

A snapshot with clones can't be destroyed: zfs-file-history names the clones, and you destroy or promote them first.
It never destroys a clone along with its snapshot (`zfs destroy -R`).

## Roll back

"Roll back" resets the dataset to the snapshot: all changes since then are lost, and so are the newer snapshots
(`zfs rollback`). zfs-file-history lists what would be lost first, and asks you to type the full name of the snapshot, e.g.
`tank/home@daily-2026-12-01`. To keep everything, [clone](#clone) the snapshot instead: its state becomes a new
dataset next to the current one. A newer snapshot that is held or has clones stops the rollback: release the hold, or
destroy or promote the clone first.
