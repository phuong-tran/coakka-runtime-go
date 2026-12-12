# CoAkka Runtime Go

![CoAkka](https://raw.githubusercontent.com/phuong-tran/coakka-samples/main/docs/common/assets/brand/coakka-logo.png)

**Your work. Your language. Connected.**

CoAkka Runtime connects named application handlers across languages and
processes for requests, replies and events. Register a handler or call a service from Go.

[CoAkka Portal](https://coakka.io) · [Benchmarks](https://github.com/phuong-tran/coakka-publish/blob/main/coakka-runtime/benchmark/README.md) · [Pi 5 replay guide](https://github.com/phuong-tran/coakka-publish/blob/main/docs/pi5-benchmark-quickstart.md)

[CoAkka HTTP Runtime](https://github.com/phuong-tran/coakka-publish/tree/main/coakka-http-runtime) serves frontends and HTTP APIs and makes outbound HTTP calls.
[CoAkka Logger](https://github.com/phuong-tran/coakka-samples/blob/main/docs/coakka-logger/README.md) provides bounded application logging with explicit acceptance and delivery outcomes.

- Technical support at [support@coakka.io](mailto:support@coakka.io)
- General inquiries at [contact@coakka.io](mailto:contact@coakka.io)

> Private 3.4.1 candidate. Use the local candidate archive for verification.
> The registry and Git tag commands illustrate installation after publication.

## Contents

- [Overview](#overview)
- [Install and quickstart](#install-and-quickstart)
- [Compatibility and versions](#compatibility-and-versions)
  - [Version 3.4.1](#version-341)
- [Upgrade or migrate](#upgrade-or-migrate)
- [Features and guides](#features-and-guides)
  - [Connection strategy](#connection-strategy)
  - [File Lane](#file-lane)
  - [Stream Lane](#stream-lane)
- [Deployment](#deployment)
- [Samples, benchmarks and support](#samples-benchmarks-and-support)
- [Sponsorship](#sponsorship)
- [License](#license)

## Overview

The Go connector exposes Core's request, reply and resource contracts
through Go types and application-owned handlers.

CoAkka is a polyglot, cross-platform ecosystem. Each product has its own
packages, supported hosts and lifecycle. An application can use one product
or combine them.

**CoAkka Runtime** is an embedded runtime for service-to-service and local
application work across languages and hosts. The application owns its
handlers and business logic. Core handles delivery.

- Named targets route request/reply and one-way events to local or peer
  handlers. Envelopes carry the payload and delivery metadata. Core
  matches replies and enforces request deadlines.
- Bounded queues limit admitted work. Core reports refusals, timeouts
  and structured deadletters when delivery fails.
- Versioned route snapshots let supported hosts update routing live.
  Peer connections use multiplexed TCP by default and can use TLS or
  mutual TLS.
- Health, pressure counters and optional monitoring expose delivery
  behavior. File Lane transfers bulk data and Stream Lane carries
  framed streams.

[Runtime guides](https://github.com/phuong-tran/coakka-samples/blob/main/docs/coakka-runtime/README.md) ·
[Messages and routing](https://github.com/phuong-tran/coakka-samples/blob/main/docs/coakka-runtime/explanation/runtime-message-and-routing-model.md)

**CoAkka HTTP Runtime** is a full HTTP server and client for browser
frontends, HTTP APIs and upstream services. Select a standalone HTTP/1.1, HTTP/2 or HTTP/3 listener,
or serve buffered requests and replies across all three on one HTTPS port
with the MultiProtocol profile. MultiProtocol serves buffered exchanges.
Use a standalone listener for streaming, SSE or WebSocket. The standalone
feature set includes:

- Bounded admission and backpressure limit active exchanges and resource
  use. Typed outcomes identify overload and resource refusals.
- Static frontend assets, single-page application fallback, file downloads
  and byte ranges, plus optional compression for buffered responses.
- Streaming uploads and responses, Server-Sent Events (SSE), and WebSocket
  sessions over HTTP/1.1.
- Outbound HTTP calls with deadlines and cancellation, TLS and mutual TLS
  where supported by the listener profile, and graceful shutdown.
- Health and effective-configuration inspection, optional monitoring,
  and live route or handler updates on supported profiles.

[HTTP Runtime features and protocol support](https://github.com/phuong-tran/coakka-samples/blob/main/docs/coakka-http-runtime/reference/FEATURES.md) ·
[Serve a frontend and backend](https://github.com/phuong-tran/coakka-publish/blob/main/docs/coakka-http-runtime/explanation/frontend-and-backend.md) ·
[HTTP Runtime for Go](https://github.com/phuong-tran/coakka-publish/tree/main/coakka-http-runtime/go)

**CoAkka Logger** provides application logging with bounded storage,
explicit admission and delivery outcomes, and observable backpressure.
[Logger guide](https://github.com/phuong-tran/coakka-samples/blob/main/docs/coakka-logger/README.md)

**Optional integrations** include Runtime Addons for tasks such as
acquiring files before File Lane delivery, and HTTP Runtime Inspect for
route inspection and OpenAPI export when a service enables inspection.
[Runtime Addons](https://github.com/phuong-tran/coakka-samples/blob/main/docs/coakka-runtime/guides/runtime-addons.md) ·
[HTTP Runtime Inspect](https://github.com/phuong-tran/coakka-publish/blob/main/docs/coakka-http-runtime/inspect/metadata-and-openapi.md)

A Go service can serve browser traffic through HTTP Runtime, call a
pricing handler in another language through Runtime, and record the outcome
with CoAkka Logger. [Runnable examples](https://github.com/phuong-tran/coakka-samples)

## Install and quickstart

With cgo enabled and a target C11 compiler available, run these commands in
the directory containing your application's `go.mod`.

```sh
go get github.com/phuong-tran/coakka-runtime-go/v3@v3.4.1
go list -m github.com/phuong-tran/coakka-runtime-go/v3
```

The selected module version is `v3.4.1`. Import the module with the `/v3`
suffix. To run the bundled first request and verify shutdown, use the tagged
checkout.

```sh
git clone --branch v3.4.1 --depth 1 https://github.com/phuong-tran/coakka-runtime-go.git
cd coakka-runtime-go
go run ./examples/first-run
```

The example prints `accepted-hello` and closes the runtime host.
[Go samples](https://github.com/phuong-tran/coakka-samples/tree/main/coakka-runtime/go)

## Compatibility and versions

Connector versions use `MAJOR.MINOR.REVISION`. The first two numbers identify
the Core generation and the last number identifies the connector revision.

## Version `3.4.1`

`3.4.1` is revision 1 on Core 3.4 build `2af7d7bbff82400ef7a4193ea74e764c67c8e5e8`, ABI 1.
The release refreshes the package documentation and keeps the same native SDK.

Build with cgo enabled and a C11 compiler for the target. The module has no
external Go dependencies and embeds the native image for the target.

| Target | Minimum Go version | Platform |
| --- | --- | --- |
| `darwin/arm64` | 1.22.12 | macOS 13 or later |
| `linux/amd64`, `linux/arm64` | 1.22.12 | glibc 2.36 or later |
| `windows/amd64` | 1.22.12 | Windows x64 |
| `windows/arm64` | 1.25.5 | Windows 11 ARM64 with a native ARM64 cgo compiler |

[Platform compatibility](https://github.com/phuong-tran/coakka-publish/blob/main/docs/coakka-runtime/reference/compatibility-matrix.md)

## Upgrade or migrate

Run the same `go get` command to upgrade from v3.3.1. Keep the module and
import path `github.com/phuong-tran/coakka-runtime-go/v3`, then review the
updates to `go.mod` and `go.sum`.

When migrating a v1 application, change the module and imports to `/v3`
and recompile against the current constructors, runtime metadata and typed
errors. Refer to the [migration notes](RELEASE_NOTES.md).

## Features and guides

### Request and reply

Create a host with `StartRuntimeHost` and register a handler with
`RegisterPayloadHandler` or the typed handler APIs. Send raw bytes with
`AskPayload`. Core matches requests and owns deadlines and terminal status.
The Go connector copies values that must outlive a native lease.

### Connection strategy

Omit `ConnectionStrategy` in `ConnectorStartSpec` to select Core's
persistent TCP multiplexing. The default supports up to **8 remote calls
per batch** and **16 in-flight exchanges per connection**. Read the accepted
mode with `TCPConnectionConfig()`. Set a `RuntimeTCPConnectionStrategySpec`
at construction to select another mode. Create a new runtime to change it.
[Go transport configuration](TRANSPORT_CONFIGURATION.md) ·
[Connection strategy guide](https://github.com/phuong-tran/coakka-samples/blob/main/docs/coakka-runtime/reference/connection-strategies.md)

### TCP and credentials

Plaintext is the Core startup default. Set the startup security spec to TLS
or mutual TLS when the deployment needs it. Read the accepted mode and
credential generation through `TCPSecurityInfo()`.
[TLS and mutual TLS](https://github.com/phuong-tran/coakka-samples/blob/main/docs/coakka-runtime/reference/tls-and-mtls.md)

### Monitoring

Optional collection is off by default. Set `Monitor: &RuntimeMonitorOptions{Enabled: true}`
in `ConnectorStartSpec` to enable it. Read accepted state with
`MonitorIsEnabled()` and data with `MonitorSnapshot(...)`.
[Monitoring guide](https://github.com/phuong-tran/coakka-samples/blob/main/docs/coakka-runtime/operations/runtime-monitoring.md)

### Hot reload

Use `ApplySnapshot(...)` for a newer route snapshot and `ApplyTCPSecurity(...)`
to reload credentials in the active TLS or mutual TLS mode. Inspect the
result and active generation. Use a new runtime for a different security
mode or connection strategy.
[Go credential reload](TRANSPORT_CONFIGURATION.md#tls-reload) ·
[Route snapshot generations](https://github.com/phuong-tran/coakka-samples/blob/main/docs/coakka-runtime/guides/runtime-cluster-routing.md#route-generation-discipline)

### Shutdown

Close the host from its application owner after handlers finish.
Propagate both the operation and close errors. A refused close retains the
owners for a retry. Keep handler work short so the host can continue serving.

### File Lane

Use `FileLane` for bulk transfer and owner grants to direct transfers to a
prepared receiver. Read completion and refusal from Core.
[File transfer guide](https://github.com/phuong-tran/coakka-samples/blob/main/docs/coakka-runtime/guides/runtime-file-transfer.md)

### Stream Lane

Use `StreamLane` for framed streams and follow callback lifetime and
shutdown rules when retaining data.
[Streaming guide](https://github.com/phuong-tran/coakka-samples/blob/main/docs/coakka-runtime/guides/runtime-streaming.md)

## Deployment

Run the connector inside your Go application. Leave `COAKKA_RUNTIME_LIB`
unset to select the embedded image. The runtime cache verifies the extracted
image before loading it. See [consumer deployment](CONSUMING.md) for the
cache and executable requirements.

| Environment | Where to start |
| --- | --- |
| LAN | Connect processes over TCP using reachable endpoints. Configure TLS or mutual TLS when the deployment requires authenticated peers. [Cluster routing](https://github.com/phuong-tran/coakka-samples/blob/main/docs/coakka-runtime/guides/runtime-cluster-routing.md) |
| Containers and Kubernetes | Set runtime identity and routes at startup. Use your service DNS and normal rollout process. [Container and Kubernetes guide](https://github.com/phuong-tran/coakka-samples/blob/main/docs/coakka-runtime/operations/containerized-runtime.md) |
| Bare-metal hosts and VMs | Install the package for the supported OS, architecture and app-host version. Follow the platform and lifecycle checks for your service. [Production readiness](https://github.com/phuong-tran/coakka-samples/blob/main/docs/coakka-runtime/operations/production-readiness.md) |
| Edge and IoT gateways | Use a compatible host, such as a Raspberry Pi 5 running Linux ARM64. Check the native package and app-host floors first. [Edge and IoT guide](https://github.com/phuong-tran/coakka-samples/blob/main/docs/coakka-runtime/previews/edge-iot-android.md#edge-linux-first) |

[Runtime operations guide](https://github.com/phuong-tran/coakka-samples/blob/main/docs/coakka-runtime/operations/README.md)

## Samples, benchmarks and support

- [CoAkka Samples](https://github.com/phuong-tran/coakka-samples) for runnable examples across the ecosystem.
- [CoAkka Publish](https://github.com/phuong-tran/coakka-publish) for releases, archives, checksums and platform evidence.
- [Runtime benchmarks](https://github.com/phuong-tran/coakka-publish/blob/main/coakka-runtime/benchmark/README.md) and the [benchmark quickstart](https://github.com/phuong-tran/coakka-publish/blob/main/docs/pi5-benchmark-quickstart.md).
- [CoAkka documentation](https://github.com/phuong-tran/coakka-samples/blob/main/docs/README.md) and the [AI-assisted integration guide](https://github.com/phuong-tran/coakka-samples/blob/main/docs/coakka-runtime/guides/ai-assisted-integration.md). Use the exact package and runnable sample when generating application code.

[Contact and support guide](https://github.com/phuong-tran/coakka-samples/blob/main/docs/common/contact-and-support.md)

## Sponsorship

Sponsorship helps maintain CoAkka's connector testing, documentation
and releases. [Sponsor CoAkka on GitHub](https://github.com/sponsors/phuong-tran).
For sponsorship and licensing inquiries, email
[contact@coakka.io](mailto:contact@coakka.io).

## License

**Free for application use, including commercial and production use.**

Connector source, types, samples and documentation use the
[Apache License 2.0](https://github.com/phuong-tran/coakka-samples/blob/main/LICENSE).
Bundled native files use the
[CoAkka Native Artifact License 1.2](https://github.com/phuong-tran/coakka-samples/blob/main/NATIVE-LICENSE.md).
The native terms permit ordinary application, commercial and SaaS use.
Offering CoAkka itself as a managed runtime or infrastructure requires a
separate agreement. Each package includes offline license and notice files.
[Package licensing](https://github.com/phuong-tran/coakka-samples/blob/main/docs/common/package-licensing.md)
