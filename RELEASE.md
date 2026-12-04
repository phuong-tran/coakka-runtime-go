# Verify CoAkka Runtime Go 3.3.2

The Git tag `v3.3.2` identifies version 3.3.2 of the Go module
`github.com/phuong-tran/coakka-runtime-go/v3`. It includes Core 3.3,
build `16bdd692faf918d1a959c073ad20318392659f4b`, ABI 1.

Download the exact module with the Go toolchain and inspect its identity.

```sh
go mod download -json github.com/phuong-tran/coakka-runtime-go/v3@v3.3.2
```

Check the returned `Path` and `Version`. The `Sum` and `GoModSum` fields
identify the module contents and its `go.mod`. A default Go installation checks
these hashes against the public Go checksum database.

From the tagged checkout or extracted source archive, verify the file
inventory with `sha256sum -c SHA256SUMS` on Linux or
`shasum -a 256 -c SHA256SUMS` on macOS.

See the [consumer guide](CONSUMING.md) for prerequisites and
[Current packages](https://github.com/phuong-tran/coakka-samples/blob/main/docs/common/current-packages.md)
for the project's package ledger.
