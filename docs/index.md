# zfs-file-history

zfs-file-history is a terminal UI for the snapshots of ZFS. It shows a folder next to its snapshots, says which files
changed, were added or deleted since each snapshot, and restores a file or folder from any of them. It also
shows what the snapshots are stored on: the datasets, the pools and their disks.

![zfs-file-history: the files of a folder next to the snapshots of its dataset, then the datasets, pools and disks](https://raw.githubusercontent.com/markusressel/zfs-file-history/main/screenshots/demo.gif)

## What it does

**Files and their history**

- Browse a folder and compare it with any snapshot: added, modified and deleted files at a glance.
- Find files deleted long ago: the list also shows what only other snapshots have.
- The history of a file: the snapshots in which it changed, with a diff of each version.
- The history of a folder: what changed in it, and its size and number of files over time.
- Restore a file or a folder from a snapshot.

**Datasets and snapshots**

- All datasets as a tree, with their space, properties and delegated permissions (`zfs allow`).
- Create, clone, hold, destroy and roll back snapshots; mount datasets and load their keys.
- Destroying lists what would be lost first; destroying a dataset or a pool and rolling back ask you to type its name.

**Pools and disks**

- The health of the pools, and the progress of scrubs, resilvers and TRIMs on every page.
- Alerts when a pool or a disk has a problem, and which files are damaged.
- Temperatures and SMART health of the disks, without waking sleeping disks.
- Scrub, TRIM, clear errors and upgrade pools; the history of a pool: who did what, when.

## Quick start

```shell
cd ~/projects/report
zfs-file-history
```

zfs-file-history opens the folder you start it in. Select a file, then a snapshot on the right (`⭾`): the files are
compared with it. Back in the files (`⭾`), `ctrl+r` restores the selected file from that snapshot, after asking; the file you have now is replaced.

Next: [Install](getting-started/install.md), then [First steps](getting-started/first-steps.md).
