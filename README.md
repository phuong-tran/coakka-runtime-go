# CoAkka Runtime Go 3.3.1

![CoAkka](https://raw.githubusercontent.com/phuong-tran/coakka-samples/main/docs/common/assets/brand/coakka-logo.png)

CoAkka Runtime embeds a native runtime in a Go application. Register a handler
under a target name, then send requests and receive replies or deadletters.
The connector also supports File Lane and Stream Lane transfers and native TCP
with TLS or mutual TLS (mTLS).

For public HTTP APIs and outbound HTTP calls, CoAkka HTTP Runtime provides a
separate Go server and client with streaming, Server-Sent Events and WebSockets.
[HTTP Runtime for Go](https://github.com/phuong-tran/coakka-publish/tree/main/coakka-http-runtime/go)

## Install or upgrade

From the directory containing your application's `go.mod`, install the module
or upgrade an existing v3 dependency to the exact Git tag. Check the selected
version with the second command.

```sh
go get github.com/phuong-tran/coakka-runtime-go/v3@v3.3.1
go list -m github.com/phuong-tran/coakka-runtime-go/v3
```

The expected module version is `v3.3.1`. Keep `/v3` in both the module
requirement and the import path. In the tag, `3.3` identifies the bundled Core
generation and the final `1` is the Go connector's first revision on that
generation. This version includes Core build
`16bdd692faf918d1a959c073ad20318392659f4b` (ABI 1) and retains the public
3.0.0 Go API. [Current packages](https://github.com/phuong-tran/coakka-samples/blob/main/docs/common/current-packages.md)

## Build requirements

Build with cgo enabled and a C11 compiler for the target. The module has no
external Go dependencies. The application embeds the native image for its
`GOOS/GOARCH`.

| Target | Minimum Go version | Platform |
| --- | --- | --- |
| `darwin/arm64` | 1.22.12 | macOS 13 or newer |
| `linux/amd64`, `linux/arm64` | 1.22.12 | Linux with glibc 2.36 or newer |
| `windows/amd64` | 1.22.12 | Windows x64 |
| `windows/arm64` | 1.25.5 | Windows 11 ARM64 with a native ARM64 cgo compiler |

## First run

From this module's source checkout, run the request/reply example.

```sh
go run ./examples/first-run
```

The example sends `hello` to a local handler, prints `accepted-hello` and closes the host.

## Application shape

Import the connector with a local application alias.

```go
import coakka "github.com/phuong-tran/coakka-runtime-go/v3"
```

Start a runtime host with the application's identity and routes, register
handlers, make typed requests and propagate both operation and close failures.
[Go samples](https://github.com/phuong-tran/coakka-samples/tree/main/coakka-runtime/go) show basic requests, deadletters and File fan-out.
For the File Lane API and delivery contract, read the
[file transfer guide](https://github.com/phuong-tran/coakka-samples/blob/main/docs/coakka-runtime/guides/runtime-file-transfer.md).

Core resolves omitted configuration to AUTO execution and MULTIPLEXED
connections. Core owns effective configuration, capability probes, admission,
deadlines, terminal causes and native shutdown. Inspect its accepted snapshots;
do not reconstruct native state from submitted preferences.

Go owns Go values, callback/goroutine scheduling and FFI memory safety.
Handler payloads and returned snapshots are copied before native leases retire.
Handlers must return promptly; cancellation and close are explicit lifecycle
operations. A failed close retains owners for the documented retry law.

To use the bundled Core, pass an empty runtime-library path and leave
`COAKKA_RUNTIME_LIB` unset. The loader extracts the selected image to a cache
keyed by its digest and verifies the cached bytes before use. Concurrent starts
can reuse this image. A corrupt entry causes startup to fail.
`COAKKA_RUNTIME_CACHE_DIR` selects a different cache directory.

## Migration from v1

Change imports and requirements to /v3 and recompile. Runtime metadata uses
TransportProvider/AllocatorProvider and TransportBindHost/TransportBindPort
rather than the old SouthboundBackend/AllocatorBackend and SouthboundBind*
fields. The module no longer depends on generated message bindings.
Review current constructors, typed values and error handling instead of
retaining accidental source or binary compatibility aliases.

Core-issued unknown numeric statuses and labels remain unknown values.
Feature-unavailable errors follow a successful capability inspection;
inspection failures retain their actual cause. Queue, frame and transport
defaults are resolved by Core outside request hot paths.

For examples across languages, browse [CoAkka Samples](https://github.com/phuong-tran/coakka-samples).
The project maintains a [public Runtime benchmark page](https://github.com/phuong-tran/coakka-publish/blob/main/coakka-runtime/benchmark/README.md).

See [consumer deployment](CONSUMING.md), [transport configuration](TRANSPORT_CONFIGURATION.md),
[release controls](RELEASE.md) and [migration notes](RELEASE_NOTES.md).
The shared [documentation](https://github.com/phuong-tran/coakka-samples/blob/main/docs/README.md)
owns cross-language concepts and lifecycle guidance.

## License

Connector source uses [Apache License 2.0](LICENSE). The bundled Core uses the
[CoAkka Native Artifact License 1.2](NATIVE-LICENSE.md). See the
[package license map](PACKAGE-LICENSE.md) and [NOTICE](NOTICE).
