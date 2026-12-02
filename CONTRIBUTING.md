# Contributing

## Commits

This project follows [Conventional Commits](https://www.conventionalcommits.org/). The changelog is generated from them, so only these types reach it:

| Prefix    | Changelog section |
| --------- | ----------------- |
| `feat:`   | Features          |
| `fix:`    | Bug Fixes         |
| `perf:`   | Performance       |
| `revert:` | Revert            |

`docs:`, `style:`, `refactor:`, `test:`, `build:`, `ci:` and `chore:` are kept out of the changelog. Breaking changes use `feat!:` or a `BREAKING CHANGE:` footer.

Squash when merging, so one pull request becomes one changelog line.

## Before opening a pull request

```bash
make fmt
make vet
make test
```

## Releasing

Maintainers only. Images are built and published to `ghcr.io/dottmp/asduptime` by `.github/workflows/release.yml` on any `v*` tag.

1. Clean tree, on `main`.
2. `make release VERSION=0.2.0` — prepends `CHANGELOG.md` using git-cliff, commits `chore(release): v0.2.0`, tags `v0.2.0`.
3. `git push --follow-tags`.

`make release` needs [git-cliff](https://git-cliff.org) installed locally (`pacman -S git-cliff`, `cargo install git-cliff`, or a release binary). `make changelog` previews the next entry without writing anything.
