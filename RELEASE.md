# Verifying Go connector 3.3.1

The private candidate for the future tag `v3.3.1` identifies `github.com/phuong-tran/coakka-runtime-go/v3`
with bundled Core 3.3, build `16bdd692faf918d1a959c073ad20318392659f4b`,
ABI 1. Publication is closed until every mandatory connector gate passes and
the owner authorizes the coordinated release. Once released, Go verifies the
module with its checksum database.

```sh
go mod download -json github.com/phuong-tran/coakka-runtime-go/v3@v3.3.1
```

From the tagged checkout, or from the extracted release archive, verify
the package inventory with `sha256sum -c SHA256SUMS` (or
`shasum -a 256 -c SHA256SUMS` on macOS). The GitHub release also supplies
a SHA-256 file for the attached archive.

See the [consumer guide](CONSUMING.md) for prerequisites and the
[package ledger](https://github.com/phuong-tran/coakka-samples/blob/main/docs/common/current-packages.md)
for the current release.
