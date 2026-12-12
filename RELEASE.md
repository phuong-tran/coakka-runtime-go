# Verify CoAkka Runtime Go 3.4.1

> Private 3.4.1 candidate. Use the local candidate archive for verification.
> The registry and Git tag commands illustrate installation after publication.

The Git tag `v3.4.1` identifies version 3.4.1 of the Go module
`github.com/phuong-tran/coakka-runtime-go/v3`. It includes Core 3.4,
build `2af7d7bbff82400ef7a4193ea74e764c67c8e5e8`, ABI 1.

Download the exact module with the Go toolchain and inspect its identity.

```sh
go mod download -json github.com/phuong-tran/coakka-runtime-go/v3@v3.4.1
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
