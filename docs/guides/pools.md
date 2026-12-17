# Pools

The pools page (`3`) lists the pools with their health, size and how full they are. Next to the list, or below it
in a narrow terminal, the page shows the status of the selected pool (its state, the last scrub, errors) and its
devices with their errors, temperatures and SMART health (see [Disks](disks.md)).

## Activities and alerts

Below the header of every page, a bar shows what runs on the pools: a scrub, a resilver, a TRIM, the removal of a
device or the expansion of a raidz. It shows the progress, the amount done, the rate and the time left. A click on
the time left switches between three ways to show it: the time left, the time at which it ends, and both. A click on
the name of the pool or on its progress bar shows the pool on the pools page.

Above it, a bar of alerts comes up by itself when something is wrong: a pool that is not ONLINE, data errors,
devices that failed, disks at their critical temperature or with SMART problems. The most severe comes first. A
click on an alert shows the problem:

- data errors: the list of the [damaged files](damaged-files.md);
- a temperature or SMART problem: the disks of the pool on the disks page;
- anything else: the pool on the pools page.

zfs-file-history reads the status of the pools every minute, every 5 seconds while something runs, and right away
when ZFS reports an event (with the [live updates](../configuration/permissions.md#sudoers-rules) allowed).

## Actions

`Enter` lists the actions for the selected pool:

| Action | What it does |
|---|---|
| Start, pause, resume, cancel scrub | Read and verify all data of the pool, and repair what can be repaired (`zpool scrub`) |
| Start, cancel TRIM | Tell the devices which blocks are unused, e.g. SSDs (`zpool trim`) |
| Clear errors | Reset the error counters of the devices, and retry the ones that failed (`zpool clear`) |
| Upgrade pool | Enable all features the installed ZFS supports (`zpool upgrade`); offered while `zpool status` suggests it |
| Enable features | Choose single features to enable |
| Destroy pool | Destroy the pool with all its data |

Which scrub and TRIM actions the list offers depends on what runs now. While no scrub runs, it offers to start one
(not during a resilver); while one runs, to pause or cancel it; while one is paused, to resume or cancel it. While
no TRIM runs, it offers to start one; while one runs, to cancel it.

Only root may run these actions. zfs-file-history first tries them as your user, then with `sudo -n`:

- Scrub, TRIM, clearing errors and upgrading run without a password once the
  [rule for pool actions](../configuration/permissions.md#sudoers-rules) is installed. Without it,
  zfs-file-history offers to run the command once with sudo, to install the rule, or to copy the command.
- Enabling single features and destroying a pool are never part of the rule. zfs-file-history offers to run the
  command once with sudo, or to copy it.

!!! warning "Upgrading can't be undone"
    Once a feature is enabled, older versions of ZFS, and boot loaders like GRUB, may not be able to read the pool
    any more. Upgrading and enabling features are confirmed by typing the name of the pool.

### Enable single features

"Enable features" lists the features of the pool, grouped by whether they can be enabled. Features that can't be
enabled are grayed out with the reason: already enabled, not allowed by the `compatibility` property of the pool
(e.g. `compatibility=grub2`), or not supported by the loaded kernel module.

1. Select a feature and press `Space` to check it. A click checks the highlighted row; a click on another row first
   selects it.
2. Press `Enter` to enable the checked features.
3. Type the name of the pool to confirm.

The sudoers rule leaves this out on purpose: it would allow setting any property of a pool.

### Destroy a pool

Destroying a pool can't be undone. zfs-file-history first lists the datasets of the pool (the first 10, and how many
more). It refuses if a dataset of the pool is mounted at a folder of the running system, like `/`, `/boot`, `/usr` or
`/var`. You check a box that says what will be destroyed, then type the name of the pool.

zfs-file-history never uses `zpool destroy -f`: the datasets are unmounted first, and if one of them is in use, ZFS
stops before it destroys anything.

zfs-file-history doesn't offer to export a pool, or `zpool clear -F`, which discards the last transactions.
