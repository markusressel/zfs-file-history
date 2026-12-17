# Keys

The bar at the bottom of the screen shows the keys of the list that has the focus, then those of the page, then
those that work everywhere. A click on a key in the bar presses it. `:` opens the command menu, which lists every
command with what it does, also those without a key; type to search it.

This page lists all keys. Keys of the bar are written as the bar shows them: `⭾` is Tab, `ctrl+f` is Control and F.

## Everywhere

| Key | What it does |
|---|---|
| `1`, `2`, `3`, `4` | Show the page Files, Datasets, Pools or Disks |
| `alt+←`, `alt+→` | Show the page on the left or right |
| `⭾`, `shift+⭾` | Focus the next or previous list of the page |
| `:` | Open the command menu |
| `F5` | Reload the pools, datasets, snapshots and files |
| `m` | Show all messages since the start, e.g. errors |
| `T` | Switch between dates and relative times like "3 minutes ago" |
| `?`, `F1` | Hide the keys at the bottom, to make room, and show them again |
| `ctrl+q`, `ctrl+c` | Quit |

All but `T`, `?`, `F1` and `ctrl+c` work only while no dialog is open; none of the single letters work while you
type into a field.

## Lists

All lists of the application work the same way. Some keys mean something else in some lists; the tables further
down say where.

| Key | What it does |
|---|---|
| `↑`, `↓`, `PgUp`, `PgDn`, `Home`, `End` | Move the selection; `j`, `k`, `g`, `G` as in vi |
| `Enter` | List the actions for the selected entry (in lists that have actions) |
| `/`, `ctrl+f` | Filter: show only the entries that match a pattern, e.g. `*.txt` |
| `Esc` | Clear the filter |
| `F2` | Choose, order and reset the columns |
| `b` | Switch between the ways to group the entries, and none (lists that can be grouped) |
| `←`, `→`, `h`, `l` | Scroll the columns, where the list is wider than the pane |

`←` and `→` don't scroll the list of files: there they move between folders. `h` doesn't scroll where it opens a
history: in the files and the snapshots of the files page, and on the datasets and pools pages while the
[rule for the pool history](../configuration/permissions.md#sudoers-rules) is installed.

The first row of a list is its header: `↑` on the first entry selects it. With the header selected, `←` and `→`
choose the column to sort by and `Enter` switches between ascending and descending order. With the mouse, the first
click on the header selects it, the next ones sort by the clicked column or switch its order.

While you type a filter, `Enter` keeps it and goes back to the list, `Esc` removes it, and `↑`, `↓`, `PgUp`, `PgDn`
move in the list. `Backspace` on an empty filter stops typing.

## Files

The files of the folder (see [Restore a file](../guides/restore.md)):

| Key | What it does |
|---|---|
| `→` | Open the selected folder |
| `←`, `alt+↑` | Go up to the folder containing this one |
| `Enter` | List the actions for the selected file or folder |
| `h` | Show the [history of the selected file or folder](../guides/file-history.md); on the header row or in an empty folder, the history of the folder shown |
| `ctrl+r` | Restore the selected file or folder from the selected snapshot, if it is in the snapshot and differs; for a folder, asks whether with or without its content |
| `Delete`, `ctrl+d` | Delete the file or folder as it is now, after asking; the snapshots keep their copies |
| `a` | Show or hide the entries that exist only in other snapshots than the selected one |
| `o` | Show or hide the overview below the files: the details of the folder and the selected entry (also works in the list of snapshots) |

## Snapshots

The snapshots of the dataset, on the files and the datasets page (see [Snapshots](../guides/snapshots.md)). The
highlighted snapshot is the row the selection is on; `Space` marks several snapshots.

| Key | What it does |
|---|---|
| `Enter` | List the actions for the highlighted snapshot, or for all marked ones |
| `v` | Show only the snapshots in which the selected file or folder changed, or all again |
| `h` | Show the history of the selected file or folder, starting at this snapshot (files page, no snapshots marked) |
| `Space` | Mark or unmark the highlighted snapshot; `shift+↑` and `shift+↓` mark a range, `Esc` unmarks all |
| `Delete`, `d`, `ctrl+d` | Destroy the highlighted snapshot, after asking |

## The history of a file or folder

| Key | What it does |
|---|---|
| `⭾` | Switch between the versions and the diff (for a folder: the snapshots and the entries) |
| `d` | Compare each version with the version before it, or with the file or folder as it is now |
| `c` | Copy the changes (file) |
| `e` | Open the changes in the diff viewer, if one is found (file) |
| `Enter` | Restore the selected version (file). In a folder: in the snapshots, restore the folder from the selected snapshot; in the changes, restore the selected entry |
| `h` | Show the history of the selected entry (folder, in the changes) |
| `/`, `ctrl+f` | Filter the entries (folder, in the changes) |
| `F2` | Choose the columns |
| `Esc` | Close the history |

## Datasets

| Key | What it does |
|---|---|
| `Enter` | List the actions for the selected dataset |
| `e` | Show and change its properties |
| `p` | Show and change the permissions delegated to users (`zfs allow`) |
| `h` | Show the [history](../guides/pool-history.md) of the dataset, its children and snapshots (with the rule for it) |
| `t` | Switch between a tree and a flat list |
| `+` | Show the children of the dataset in the tree; if they are shown already, go to its first child |
| `-` | Hide the children of the dataset in the tree; if they are hidden already, or it has none, go to its parent |
| `*` | Hide the children of all datasets if any are shown, else show them all |
| `u` | Hide the datasets that are not mounted, or show them again |

## Pools

| Key | What it does |
|---|---|
| `Enter` | List the actions for the selected pool: scrub, TRIM, clear its errors, ... |
| `h` | Show the [history](../guides/pool-history.md) of the pool (with the rule for it) |

On the devices of the pool:

| Key | What it does |
|---|---|
| `Enter` | Show the first disk of the pool on the disks page, with its SMART values (with the rule for disk health, once they have been read) |
| `s` | Read the SMART values again, without waking up sleeping disks (once they have been read) |
| `t` | Read the temperatures, also of idle hard disks (disks with a temperature sensor) |

A click on the name, the SMART health or the temperature of a device shows its disk on the disks page; a click on
the gray temperature of an idle hard disk reads it.

## Disks

In the list of disks:

| Key | What it does |
|---|---|
| `s` | Read the SMART values again, without waking up sleeping disks |
| `t` | Read the temperatures, also of idle hard disks |
| `b` | Group the disks by kind (hard disk or SSD), by pool, or not at all |

## The history of a pool

| Key | What it does |
|---|---|
| `b` | Switch between the groups and the list of all records |
| `Enter`, `+`, `-` | Expand and collapse the selected group (in the groups) |
| `*` | Expand or collapse all groups (in the groups) |
| `F2` | Choose the columns |
| `i` | Show or hide the events ZFS logged by itself (in the list of all records) |
| `/`, `ctrl+f` | Filter |
| `Esc`, `q` | Close |

## Damaged files

| Key | What it does |
|---|---|
| `Enter` | Show the file on the files page |
| `f` | Find objects without a path in the snapshots (if there are any) |
| `s` | Install the rule for damaged files (offered while only root may list them, see [Permissions](../configuration/permissions.md#sudoers-rules)) |
| `Esc`, `q` | Close |

## Dialogs

Most dialogs list options, e.g. the actions for an entry:

| Key | What it does |
|---|---|
| `↑`, `↓` | Select an option |
| `1` … `9` | Select the option with this number |
| `Enter` | Run the selected option |
| `Esc` | Close the dialog without doing anything |

Some dialogs have a checklist above the options, e.g. destroying a pool. `↑` and `↓` move between the checklist and
the options, and so does `⭾`. `Space` or `Enter` checks or unchecks the selected item.

In the features of a pool, `Space` checks or unchecks the selected feature and `Enter` enables the checked ones.

Destroying a dataset or a pool, rolling back a dataset, upgrading a pool and enabling its features are confirmed by
typing the full name the dialog asks for, e.g. the name of the pool. Type it and press `Enter`; `Esc` cancels. No option and no other key confirms
them.

A click checks or unchecks only the highlighted row of a list of switches (a checklist, the features of a pool); a
click on another row first selects it, so a stray click changes nothing.

## Mouse

Everything that reacts to the mouse is highlighted while the mouse is on it: the page tabs, the keys at the bottom,
the bars of the activities and alerts, the devices, temperatures and SMART values of a pool, and the names of the
pools in the details of a disk. The boundary between two panes can be dragged; a right click on it goes back to the
automatic size.

### Copy text

Drag over the text of a pane to select it; it is copied when you release the button. A second click on a word
copies the word. Both use OSC 52: the terminal puts it on the clipboard, also over SSH. Not all terminals support it, and some ask first.
