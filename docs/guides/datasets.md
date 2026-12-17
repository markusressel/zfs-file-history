# Datasets

The datasets page (`2`) lists the datasets of all pools as a tree, with how much space each one uses. The pane next to
the list describes the selected dataset: whether all is well, its place in the pool, its space (data, snapshots,
children) and how much compression saves, its mount point, encryption, and your permissions on it. Below that pane,
the snapshots of the selected dataset are listed.

`t` switches between the tree and a flat list, `+` and `-` show and hide the children of a dataset (or a click on
`▸` and `▾`), `*` those of all datasets. The datasets that are not mounted, e.g. the boot environments of a system, are
hidden; the bottom of the list says how many, and `u` shows them.

## Actions

`Enter` lists the actions for the selected dataset; the ones that don't apply to it are not offered:

| Action | What it does |
|---|---|
| Open in file browser | Show its files on the files page |
| Create snapshot | A snapshot of the dataset (`zfs snapshot`); "recursive" also of all its children, at once |
| Permissions | Show and change the [delegated permissions](#permissions) (`p`) |
| Properties | Show and change its [properties](#properties) (`e`) |
| Promote clone | Make a clone independent of the snapshot it was cloned from (`zfs promote`) |
| Destroy dataset | Destroy it with its files, see [below](#destroy-a-dataset) |
| Mount, Unmount | Mount the dataset at its mount point, or unmount it with everything mounted below it |
| Load key, Unload key | Load the key of an encrypted dataset; or unload it, after unmounting all datasets encrypted with that key |

## Properties

`e` lists the properties of the dataset with their values and where each value comes from, e.g. set on this
dataset, inherited from a parent, or the default. `Enter` sets a new value for the selected property, `i` lets it
inherit its value again, and `a` adds a property that isn't listed.
zfs-file-history runs `zfs set` or `zfs inherit` as your user; if ZFS denies it, with sudo (see
[Permissions](../configuration/permissions.md#your-password-once)).

## Permissions

`p` shows which users and groups may do what on the dataset (`zfs allow`): the permissions given on it, and those it
inherits from its parents. Your own permissions can be changed there: `Space` checks or unchecks one, `a` applies the changes.
zfs-file-history runs `zfs allow` or `zfs unallow`, with sudo if ZFS denies it. For other users and groups, use
`zfs allow` in a shell. See [Delegated permissions](../configuration/permissions.md#delegated-permissions) for what
each permission is for.

## Mount and encryption keys

Linux only lets root mount a dataset. zfs-file-history tries `zfs mount` as your user, then with `sudo -n`; if that
needs a password, it offers to run it once with sudo, or shows the command to copy. Unmounting also unmounts everything
mounted below the dataset. It is refused for a dataset the running system is mounted from (e.g. `/` or `/usr`);
otherwise it asks first and lists everything it unmounts.

A key with `keylocation=prompt` is loaded in the terminal: `zfs load-key` asks for the passphrase there, so
zfs-file-history never sees it.

## Destroy a dataset

Destroying a dataset deletes its files, its snapshots and all its child datasets (with their files and snapshots)
for good. zfs-file-history first checks what would be lost, without changing anything (`zfs destroy` with a dry
run), and lists the children and snapshots. Held snapshots and snapshots with clones stop it: release the hold (see
[Snapshots](snapshots.md#hold-and-release)), or destroy or promote the clone first. With children or snapshots, you check a box first; then you confirm by typing the
full name of the dataset. Right before destroying, it checks again and refuses if
anything changed in the meantime.

It never destroys the root dataset of a pool, a dataset mounted at `/`, `/boot`, `/etc`, `/opt`, `/root`, `/srv`, `/usr`
or `/var` (or with a child mounted there). It never destroys clones of its snapshots in other places: it doesn't
use `zfs destroy -R`.
