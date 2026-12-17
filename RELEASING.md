# Releasing zfs-file-history

zfs-file-history follows [semantic versioning](https://semver.org/):

- **major** (`1.4.2` → `2.0.0`): breaking changes,
- **minor** (`1.4.2` → `1.5.0`): new features, without breaking changes,
- **patch** (`1.4.2` → `1.4.3`): bug fixes only.

## During development: breaking changes

The release notes are GitHub's list of the pull requests since the release before, sorted by their labels (see
"Release notes" in [AGENTS.md](AGENTS.md)), so the title of a pull request is written for users.

A change is breaking if an existing user may notice it after upgrading without changing anything: config semantics or
defaults, CLI flags, output or exit codes, key bindings, the saved UI state, the sudoers rules installed by `setup`,
or which ZFS versions are supported. For a breaking change:

1. describe it in the PR's "Breaking changes / upgrade notes" section, written for users: what changes, who is
   affected, what they have to do, and
2. add the `breaking-change` label to the PR.

## Cutting a release

The steps use releasekit, the maintainer's release tool, configured by [`releasekit.toml`](releasekit.toml).

1. **Collect the upgrade notes.** List the merged PRs labeled `breaking-change` since the last release:

   ```shell
   gh pr list --state merged --label breaking-change --search "merged:>$(git log -1 --format=%cI $(git describe --tags --abbrev=0))"
   ```

   Read their "Breaking changes / upgrade notes" sections; they go into the release notes in step 4.

2. **Add an upgrade warning for the Arch packages** if there are upgrade notes. Append an entry for the new version
   at the end of the notes in [`packaging/aur/zfs-file-history.install`](packaging/aur/zfs-file-history.install):

   ```text
   == 3.0.0
   The sudoers rule for the pool history changed. Run `sudo zfs-file-history setup --history` again.
   ```

   pacman shows these lines when a user upgrades across that version (both `zfs-file-history` and
   `zfs-file-history-git`). Keep each entry short and actionable; link to the release notes for details. Merge this
   change before the release.

3. **Prepare the release.** On an up-to-date `main` without local changes:

   ```shell
   releasekit release prepare 3.0.0
   ```

   It sets the default version of the [`Justfile`](Justfile) (`VERSION :=`, so local builds from the tag report it),
   shows the diff, and commits and pushes it to `main` after you confirm.

4. **Publish the release**, on an Arch Linux machine with your AUR SSH key:

   ```shell
   releasekit release publish 3.0.0 --edit
   ```

   It opens GitHub's generated release notes (the pull requests since the last release, sorted by label) in your
   editor: add the upgrade notes of step 1 at the top. Then it shows them and, after you confirm, creates the
   published GitHub release, which creates the tag.
   The tag push triggers:
   - the [Go workflow](.github/workflows/go.yml): builds the binaries (with the version from the tag) and attaches
     them to the release, keeping its title and notes. releasekit waits for it.
   - the [AUR Packages workflow](.github/workflows/aur-packages.yml): test-builds the `zfs-file-history` (from the
     tag's source tarball) and `zfs-file-history-git` packages from [`packaging/aur`](packaging/aur). It doesn't
     publish anything.

   Then it publishes the AUR packages: it updates your AUR clones (`zfs-file-history` and `zfs-file-history-git` in
   releasekit's AUR directory; missing clones are created), sets `pkgver` and the checksum of the stable package,
   test-builds both packages in a temporary directory, shows the diff and pushes after you confirm. Answering "no"
   restores the clones; so does an error, for the packages that were not pushed. Run the command again to go on: it
   finds the release. The packaging files come from git, not from your checkout: those of the stable package from the
   release tag, those of `zfs-file-history-git` from `origin/main`.

   Don't push the tag yourself: the release and its notes come from releasekit.

5. **A packaging-only fix** of a released version is published with
   `releasekit aur publish 3.0.0 --ref origin/main --pkgrel 2`.

## AUR packages

The PKGBUILDs live in [`packaging/aur`](packaging/aur) and are the source of truth; don't edit them on the AUR
directly, the next release overwrites them.

- `zfs-file-history`: built from the release tarball. Its `pkgver` and checksum are set by releasekit.
- `zfs-file-history-git`: built from `main`. It contains unreleased changes, including breaking ones; its upgrade
  warnings only fire once the corresponding version has been tagged.

Publishing is deliberately manual (`releasekit aur publish`): an AUR SSH key grants push access to every package of
the account, and a PKGBUILD runs code on users' machines, so the key is not stored in GitHub.

Both packages depend on the `zfs-utils` AUR package (libzfs and the `zfs`/`zpool` commands). CI takes it from the
[ArchZFS](https://github.com/archzfs/archzfs) repository.

Pull requests that change `packaging/aur` and release tags build both packages in CI.
