# Releasing

Releases are built by [GoReleaser](https://goreleaser.com) when a version tag
is pushed:

```sh
git tag v0.1.0
git push origin v0.1.0
```

The `release` workflow builds `linux`, `darwin` and `windows` binaries for
`amd64` and `arm64`, and publishes them with `checksums.txt` to GitHub
Releases. The installers fetch from there. To test a release locally, run
`goreleaser release --snapshot --clean`.

The installers and `whichport --update` find release files by name
(`whichport_<os>_<arch>.tar.gz`, or `.zip` on Windows, plus `checksums.txt`).
If you change `name_template` in `.goreleaser.yaml`, update `install.sh`,
`install.ps1` and `internal/update/update.go` to match.
