# Consuming CoAkka Runtime Go 3.4.1

> Private 3.4.1 candidate. Use the local candidate archive for verification.
> The registry and Git tag commands illustrate installation after publication.

From your application's module directory, install or upgrade the connector and
check the module version selected by Go.

```sh
go get github.com/phuong-tran/coakka-runtime-go/v3@v3.4.1
go list -m github.com/phuong-tran/coakka-runtime-go/v3
```

Import `github.com/phuong-tran/coakka-runtime-go/v3`. The Go toolchain embeds
one Core 3.4 image for the selected `GOOS/GOARCH`. This module includes Core
build `2af7d7bbff82400ef7a4193ea74e764c67c8e5e8`, ABI 1.

Build with `CGO_ENABLED=1` and a C11 compiler for the target. Use Go 1.22.12
or newer on macOS 13 ARM64, Linux ARM64 or x64 with glibc 2.36, and Windows
x64. Windows 11 ARM64 requires Go 1.25.5 or newer and a native ARM64 cgo
compiler. The module has no external Go dependencies.

Run the compiled app away from the module/build tree, without native-path
overrides. The loader owns image extraction, integrity and its digest-addressed
cache. Reuse and concurrent cold publication must preserve one exact image.
An existing corrupt cache entry is refused without replacement or fallback.

Applications own identity, routes, handlers, request budgets and process
shutdown. Core owns accepted defaults/effective values and causal results.
AUTO execution and MULTIPLEXED connections are omitted-input defaults.
Use returned facts, not input reconstruction, to report native state.

Always attempt host/lane cleanup on an error and preserve both failures.
Retire observation/callback borrows before native owners. Do not call process
exit from a handler. A failed native close must not delete files beneath active
I/O or discard the owner needed for a documented explicit retry.

Release builds should use trimpath and strip private debug/path data.
The qualification additionally exercises a real Go shrink/obfuscation tool and
keeps its maps privately. A passing stripped build alone is not proof of
obfuscation or whole-process leak absence.

See the [README](README.md) for migration from v1 and [RELEASE.md](RELEASE.md)
for package verification.
