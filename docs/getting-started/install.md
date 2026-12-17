# Install

zfs-file-history runs on Linux with OpenZFS. It uses the library of ZFS (libzfs) and the `zfs` and `zpool` commands
of the system, so these have to be installed: they come with ZFS itself (`zfs-utils` on Arch Linux, `zfsutils-linux`
on Debian and Ubuntu).

## Arch Linux

Two packages are in the AUR. The stable one is built from the latest release:

```shell
yay -S zfs-file-history
```

The development version is built from the latest commit of `main`. It contains changes that are not released yet,
including breaking ones:

```shell
yay -S zfs-file-history-git
```

Both packages show upgrade notes when an update crosses a release with breaking changes. The `-git` package shows them once that release is published, not with the commit itself. The full notes of every version are on the
[releases page](https://github.com/markusressel/zfs-file-history/releases).

## Other distributions

Each [release](https://github.com/markusressel/zfs-file-history/releases) has a binary for amd64, arm64, ppc64le,
s390x and riscv64 (`zfs-file-history-linux-<architecture>`). It is built on Ubuntu and linked against the libzfs of
the system, so it needs ZFS installed, in a version whose libzfs is compatible; if it doesn't start because of `libzfs`, [build it yourself](#build-it-yourself). Put it somewhere on your `PATH`,
with your architecture in place of `amd64`:

```shell
curl -L -o zfs-file-history https://github.com/markusressel/zfs-file-history/releases/latest/download/zfs-file-history-linux-amd64
sudo install -m 755 zfs-file-history /usr/local/bin/zfs-file-history
```

## Build it yourself

Building needs Go, gcc, git, [just](https://github.com/casey/just) and the headers of libzfs (`libzfslinux-dev` on Debian and
Ubuntu; on Arch Linux they come with `zfs-utils`):

```shell
git clone https://github.com/markusressel/zfs-file-history.git
cd zfs-file-history
just deploy
```

`just deploy` builds the binary and installs it to `/usr/local/bin` with sudo.

## Optional programs

zfs-file-history uses these programs when they are installed:

- `sudo`: to run the commands of ZFS that only root may run. See [Permissions](../configuration/permissions.md).
- `/usr/bin/diff` (diffutils): the changes between two versions of a file, see
  [The history of a file](../guides/file-history.md).
- `smartctl` (smartmontools): the SMART values of the disks, see [Disks](../guides/disks.md).
- A diff viewer, e.g. `delta`, `difft` or `nvim`: to compare two versions of a file in the terminal, see
  [The history of a file](../guides/file-history.md#compare-in-a-diff-viewer).
- `wl-copy` (wl-clipboard), `xclip` or `xsel`: copying to the clipboard. Copying selected text works without them
  in terminals that support it, see [Copy text](../reference/keys.md#copy-text).

Next: [First steps](first-steps.md).
