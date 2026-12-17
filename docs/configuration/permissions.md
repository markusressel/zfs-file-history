# Permissions

zfs-file-history runs as your user, not as root. Browsing the files of the snapshots needs nothing special: you can
read in a snapshot what you can read in the dataset. Changing something or reading what only root may read needs one
of three kinds of permission:

- **Delegated permissions** for the operations on datasets and snapshots, e.g. creating a snapshot. ZFS lets root
  give these to a user with `zfs allow`.
- **Sudoers rules** for the `zpool` and `smartctl` commands that ZFS can't delegate, e.g. starting a scrub. The
  setup of zfs-file-history installs them.
- **Your sudo password** for everything else, e.g. setting a property or mounting a dataset: zfs-file-history runs
  each of these changes once with sudo, in the terminal.

zfs-file-history asks for each of them when an operation needs it. The commands it runs by itself, e.g. to follow the
events of ZFS, use `sudo -n`, which never asks for a password: without a rule that allows them, they fail. Started as
root, zfs-file-history needs none of these permissions.

## Delegated permissions

When an operation lacks a permission, zfs-file-history says which one on which dataset, and offers to grant it to
your user (with sudo, in the terminal) and try again. To grant the common ones at once:

```shell
sudo zfs allow $USER mount,snapshot,hold,release tank/home
```

`tank/home` is the dataset; the permissions also apply to the datasets below it. `p` on the datasets page shows the
permissions of the selected dataset and changes them (see [Datasets](../guides/datasets.md#permissions)).

!!! warning "`destroy` is not only for snapshots"
    `destroy` lets your user destroy the snapshots of `tank/home`, but also `tank/home` itself and every dataset
    below it, in zfs-file-history and with `zfs destroy` in a shell. Grant it only if that is what you want:

    ```shell
    sudo zfs allow $USER destroy tank/home
    ```

| Permission | For |
|---|---|
| `snapshot` | Creating snapshots (also needs `mount`) |
| `destroy` | Destroying snapshots and datasets (also needs `mount`) |
| `mount` | ZFS requires it for most other permissions. On Linux it does not let you mount: mounting needs root (see [below](#your-password-once)) |
| `hold`, `release` | Holding snapshots, and releasing a hold |
| `clone` | Cloning a snapshot (also needs `create` and `mount` on the parent of the clone) |
| `create` | Creating datasets below a dataset (also needs `mount`) |
| `rollback` | Rolling back to a snapshot (also needs `mount`, and `destroy` if newer snapshots are destroyed) |
| `promote` | Promoting a clone (also needs `mount`) |
| `load-key` | Loading the key of an encrypted dataset |

## Sudoers rules

Some features need `zpool` or `smartctl` commands that only root may run. The setup command allows your user to run
exactly these commands with sudo, without a password, by rules in `/etc/sudoers.d/zfs-file-history`:

| Rule | Flag | Allows | For |
|---|---|---|---|
| Live updates | `--events` | `zpool events -v -f` | New snapshots and changes of the pools show up right away, not only after `F5` |
| Damaged files | `--data-errors` | `zpool status -p -v` | Which files are [damaged by data errors](../guides/damaged-files.md) |
| Pool history | `--history` | `zpool history -il <pool>` | [What was done to a pool](../guides/pool-history.md), when and by whom |
| Disk health | `--smart` | `smartctl -j -i -H -A -n standby -- /dev/*` | The [SMART values](../guides/disks.md) of the disks; only offered if smartctl is installed |
| Pool actions | `--pool-actions` | `zpool scrub`, `trim`, `clear` and `upgrade` of a pool | The [actions on pools](../guides/pools.md#actions) |

`<pool>` stands for any pool. `/dev/*` stands for any device: `--` ends the options, and smartctl takes only one
device, so no other options can be added. The first four rules only read.

!!! warning "Pool actions include `zpool upgrade`"
    The rule for pool actions lets your user run these commands on every pool without a password, also in a shell.
    That includes `zpool upgrade`, which cannot be undone: it enables all features of the pool, and software that
    doesn't support them may not read the pool any more, e.g. an older ZFS version or a boot loader like GRUB. In
    zfs-file-history, each upgrade is confirmed by typing the name of the pool. The rule allows nothing else: not
    destroying, exporting or rewinding a pool (`zpool clear -F`).

### Run the setup

While one of the rules that only read is missing, zfs-file-history offers the missing rules at the start. The rules
that only read are checked, the rule for pool actions is not. "Don't ask again" stops the offer. "Set up permissions"
in the command menu (`:`) offers the rules at any time. Either way, zfs-file-history runs the setup with sudo in the
terminal, which asks for your password, and uses the new rules right away.

The setup can also run by hand; the application then uses the new rules from its next start. With flags, it adds
the rules of the flags without asking. This adds the four rules that only read:

```shell
sudo zfs-file-history setup --events --data-errors --history --smart
```

and this the rule for pool actions:

```shell
sudo zfs-file-history setup --pool-actions
```

Without flags, it asks for each rule that is not allowed yet:

```shell
sudo zfs-file-history setup
```

!!! note
    Without flags and without a terminal, e.g. in a script, the setup asks nothing: it adds the rules that only read
    (the one for disk health only if smartctl is installed).

It keeps the rules allowed before, so it can run again to allow more. It checks the file with `visudo` before it
installs it. `sudo -l` lists the rules your user has. To remove all rules, delete the file:

```shell
sudo rm /etc/sudoers.d/zfs-file-history
```

To remove a single rule, edit the file with `sudo visudo -f /etc/sudoers.d/zfs-file-history`.

!!! note
    sudo logs each command it runs. zfs-file-history runs these commands only when needed: the live updates once at
    the start, the history of a pool when you open it, the damaged files when the data errors of a pool change (see
    [Damaged files](../guides/damaged-files.md)), and the SMART values once an hour, or every 10 minutes while they
    are shown.

## Your password, once

Some changes have no rule on purpose. zfs-file-history runs them as your user first, and uses sudo only if ZFS
denies it:

- Setting and inheriting properties, and changing delegated permissions: it runs the command with sudo in the
  terminal, which asks for your password.
- Mounting and unmounting datasets, and loading and unloading keys: it tries `sudo -n` first. If that needs a
  password, it offers to run the command once with sudo in the terminal, or to copy it to run it yourself. A rule
  would let your user mount any dataset over the folders of the system.
- Enabling single features of a pool, and destroying a pool: it offers to run the command once with sudo in the
  terminal, or to copy it. A rule for features would allow setting any property of a pool.
