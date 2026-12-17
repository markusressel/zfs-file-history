<h1 align="center">
  <img src="docs/images/logo.svg" width="144" height="144" alt="The logo of zfs-file-history: the files of a folder next to the snapshots of its dataset">
  <br>
  zfs-file-history
</h1>
<h4 align="center">A terminal UI to browse, compare and restore the files of your ZFS snapshots.</h4>

<div align="center">

[![Programming Language](https://img.shields.io/badge/Go-00ADD8?logo=go&logoColor=white)]()
[![Latest Release](https://img.shields.io/github/release/markusressel/zfs-file-history.svg)](https://github.com/markusressel/zfs-file-history/releases)
[![AUR](https://img.shields.io/aur/version/zfs-file-history?logo=archlinux&label=AUR)](https://aur.archlinux.org/packages/zfs-file-history)
[![Documentation](https://img.shields.io/badge/docs-online-ffa333)](https://markusressel.github.io/zfs-file-history/)
[![License](https://img.shields.io/badge/license-AGPLv3-blue.svg)](/LICENSE)

</div>

<p align="center">
  <a href="https://markusressel.github.io/zfs-file-history/"><b>Documentation</b></a> ·
  <a href="https://markusressel.github.io/zfs-file-history/getting-started/install/"><b>Install</b></a> ·
  <a href="https://markusressel.github.io/zfs-file-history/getting-started/first-steps/"><b>First steps</b></a> ·
  <a href="https://github.com/markusressel/zfs-file-history/releases"><b>Releases</b></a>
</p>

<div align="center">

![Demo of zfs-file-history](./screenshots/demo.gif)

</div>

zfs-file-history shows a folder next to the snapshots of its dataset, says which files changed, were added or
deleted since each snapshot, and restores a file or folder from any of them. No more searching through
`.zfs/snapshot` by hand. It also shows what the snapshots are stored on: the datasets, the pools and their disks.

## Features

### 📂 Files and their history

* [x] Browse a folder and compare it with any snapshot: added, modified and deleted files at a glance
* [x] Find files deleted long ago: the list also shows what only other snapshots have
* [x] The history of a file: the snapshots in which it changed, with a diff of each version
* [x] The history of a folder, with its size and number of files over time
* [x] Restore files and folders from any snapshot

### 🛠️ Datasets and snapshots

* [x] All datasets as a tree, with their space, properties and delegated permissions
* [x] Create, clone, hold, destroy and roll back snapshots
* [x] Mount datasets and load their encryption keys
* [x] Destroying lists what would be lost first; destroying a dataset or a pool and rolling back ask you to type its name

### 🏥 Pools and disks

* [x] The health of the pools, and the progress of scrubs, resilvers and TRIMs on every page
* [x] Alerts when a pool or a disk has a problem, and which files are damaged
* [x] Temperatures and SMART health of the disks, without waking sleeping disks
* [x] Scrub, TRIM, clear errors and upgrade pools
* [x] The history of a pool: who did what, when

### ⚙️ Everyday use

* [x] Live updates from the events of ZFS
* [x] Filter, sort, group and choose the columns of every list
* [x] Mouse support, and copying text, also over SSH (OSC 52)
* [x] Continues where you left off

All important keys are shown at the bottom of the screen; `:` opens the command menu with everything else.

## Installation

Arch Linux, from the AUR:

```shell
yay -S zfs-file-history        # the latest release
yay -S zfs-file-history-git    # built from main, with unreleased changes
```

Other distributions: a binary for amd64, arm64, ppc64le, s390x and riscv64 is attached to each
[release](https://github.com/markusressel/zfs-file-history/releases). It needs ZFS installed. To build it yourself,
see [Install](https://markusressel.github.io/zfs-file-history/getting-started/install/).

## Quick start

```shell
cd ~/projects/report
zfs-file-history
```

Select a file, then `⭾` to the snapshots on the right and select one: the files are compared with it. `⭾` back,
`h` shows the history of the file, `ctrl+r` restores it from the snapshot.

On the first start, zfs-file-history offers to allow the few commands it needs root for (live updates, damaged files,
the history of the pools, SMART): sudoers rules for exactly these commands, see
[Permissions](https://markusressel.github.io/zfs-file-history/configuration/permissions/).

## Documentation

- [Install](https://markusressel.github.io/zfs-file-history/getting-started/install/) and
  [First steps](https://markusressel.github.io/zfs-file-history/getting-started/first-steps/)
- [How it works](https://markusressel.github.io/zfs-file-history/how-it-works/)
- [Configuration](https://markusressel.github.io/zfs-file-history/configuration/) and
  [Permissions](https://markusressel.github.io/zfs-file-history/configuration/permissions/)
- Guides: [Restore a file](https://markusressel.github.io/zfs-file-history/guides/restore/),
  [The history of a file](https://markusressel.github.io/zfs-file-history/guides/file-history/),
  [Snapshots](https://markusressel.github.io/zfs-file-history/guides/snapshots/),
  [Datasets](https://markusressel.github.io/zfs-file-history/guides/datasets/),
  [Pools](https://markusressel.github.io/zfs-file-history/guides/pools/),
  [Disks](https://markusressel.github.io/zfs-file-history/guides/disks/),
  [The history of a pool](https://markusressel.github.io/zfs-file-history/guides/pool-history/),
  [Damaged files](https://markusressel.github.io/zfs-file-history/guides/damaged-files/)
- Reference: [Commands](https://markusressel.github.io/zfs-file-history/reference/cli/),
  [Keys](https://markusressel.github.io/zfs-file-history/reference/keys/),
  [Files](https://markusressel.github.io/zfs-file-history/reference/files/)
- [Development](https://markusressel.github.io/zfs-file-history/development/)

## Similar projects

* [zfs-snap-diff](https://github.com/j-keck/zfs-snap-diff)
* [snapshot-explorer](https://github.com/atheriel/snapshot-explorer)

## License

```
zfs-file-history
Copyright (C) 2023  Markus Ressel

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU Affero General Public License as published
by the Free Software Foundation, either version 3 of the License, or
(at your option) any later version.

This program is distributed in the hope that it will be useful,
but WITHOUT ANY WARRANTY; without even the implied warranty of
MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
GNU Affero General Public License for more details.

You should have received a copy of the GNU Affero General Public License
along with this program.  If not, see <https://www.gnu.org/licenses/>.
```
