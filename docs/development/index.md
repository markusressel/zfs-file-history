# Development

zfs-file-history is written in Go, with [tview](https://github.com/rivo/tview) for the terminal UI and
[go-libzfs](https://github.com/kraudcloud/go-libzfs) for libzfs.

[AGENTS.md](https://github.com/markusressel/zfs-file-history/blob/main/AGENTS.md) describes how the code is
structured, the rules of tview that are easy to break, and the conventions of the code, the tests and the
documentation. [RELEASING.md](https://github.com/markusressel/zfs-file-history/blob/main/RELEASING.md) describes how
a release is made.

## Build and test

Building needs Go (the version in `go.mod`), a C compiler (the libzfs bindings use cgo),
[just](https://github.com/casey/just) and the headers of libzfs (`libzfslinux-dev` on Debian and Ubuntu). The tests
need neither ZFS nor root.

```shell
just build    # bin/zfs-file-history
just test
just check    # what CI checks, except codespell and the docs
```

## Documentation

This site is built with [Zensical](https://zensical.org) from the folder `docs/`. The recipes run it with `uvx`, so
they need [uv](https://docs.astral.sh/uv/), not Zensical itself:

```shell
just docs-serve   # preview on http://localhost:8001
just docs         # build it; a broken link fails
```
