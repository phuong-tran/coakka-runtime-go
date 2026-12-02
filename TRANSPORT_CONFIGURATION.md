# Go Runtime Transport Configuration

The public CoAkka C ABI is the semantic authority. The Go connector copies all
results and snapshots into Go-owned values; it does not invent lifecycle,
capability, validation, or edition behavior.

## Startup Contract

Set `Network`, `ConnectionStrategy`, `Security` and `Monitor` on
`ConnectorStartSpec` (or `ConnectorConfig`). Core accepts the connection
intent during construction. With those fields omitted, Core selects embedded
networking, AUTO execution, multiplexed TCP connections, plaintext security
and monitoring off. A non-nil `RuntimeMonitorOptions` submits an explicit
monitoring setting.

The connector applies any network and security settings before activating
routes and starting the host. If setup fails, the connector returns the error
and releases the native resources acquired for that host. A refused security
setting returns a `RuntimeTCPSecurityApplyError` with Core's result.
Independent hosts can run in the same process. Each owns its configuration,
handlers and lifecycle.

Use `StartupConfig()` for accepted startup settings, `NetworkConfig()` for
listener policy and endpoints, and `RuntimeCapabilities()` for the effective
capabilities of the loaded Core. Each inspection returns a snapshot and an
error. For example, this function starts a host using Core's defaults. Its
caller owns the returned host and must close it.

```go
func startOrders() (*coakka.RuntimeHost, error) {
	return coakka.StartRuntimeHost(coakka.ConnectorStartSpec{
		SystemName: "orders",
		NodeID:     "orders-1",
		Routes:     []coakka.RouteSpec{coakka.LocalRouteDefault("orders.create")},
	}, "")
}
```

## Network Participation

`Network` is explicit about whether this process owns a runtime listener:

| Constructor | Listener behavior | Required addresses |
| --- | --- | --- |
| `EmbeddedNetwork()` | Explicitly selects an embedded host with no network listener. Omission lets Core select the same mode. | None; local routes use port `0`. |
| `OutboundOnlyNetwork()` | Opens no listener but allows outbound runtime connections to remote network nodes. | None on the local process. |
| `NetworkNode(bindHost, bindPort, advertiseHost, advertisePort)` | Binds a runtime listener and advertises a reachable endpoint. | Supply a bind host, a reachable advertise host and two nonzero ports. |

Use a network node only when another process or machine must connect to this
runtime. Bind may use an interface wildcard, but advertise must be a concrete
host reachable by peers. Core checks the network mode and its endpoints. It rejects an invalid
mode, a wildcard advertise host, a zero node port or listener fields on a
non-listening mode. The Go boundary checks that strings can cross the C ABI.
A failed bind aborts startup.

```go
func startOrdersNode() (*coakka.RuntimeHost, error) {
	return coakka.StartRuntimeHost(coakka.ConnectorStartSpec{
		SystemName: "orders",
		NodeID:     "orders-edge-1",
		Routes:     []coakka.RouteSpec{coakka.LocalRouteDefault("orders.create")},
		Network:    coakka.NetworkNode("0.0.0.0", 19102, "10.20.0.15", 19102),
	}, "")
}
```

See the [runtime network modes guide](https://github.com/phuong-tran/coakka-samples/blob/main/docs/coakka-runtime/reference/runtime-network-modes.md)
for embedded, outbound-only and cross-process deployment.

## Public Functions

| Function | Purpose | Result | Lifecycle and errors |
| --- | --- | --- | --- |
| `ReadRuntimeCapabilities(runtimeLibPath)` | Resolve/load one runtime library and read compiled, entitled, and effective capability bits. Pass an empty path and leave `COAKKA_RUNTIME_LIB` unset to inspect the bundled Core. | Copied `RuntimeCapabilitiesSnapshot`. | Synchronous and process-safe. The first loaded runtime-library identity remains loaded for process lifetime; a different later path is rejected. |
| `capabilities.Supports(bits)` | Require every requested bit to be effective. | Boolean; the empty bit set is supported. | Pure copied-value operation, thread-safe and non-blocking. It never infers capability from edition/package name. |
| `EmbeddedNetwork()` / `OutboundOnlyNetwork()` / `NetworkNode(...)` | Select listener ownership before runtime start. | Zero value is embedded; only a network node accepts bind/advertise fields. | Validation is synchronous. Network options are immutable after start; apply or bind failure releases the runtime handle. |
| `StartRuntimeHost(startSpec, runtimeLibPath)` / `StartConnectorOrchestrator(...)` | Start an independent runtime host. Network and optional transport specs live on `startSpec`. | Omitted network mode is embedded; omitted transport policy preserves native defaults. | Startup can block on credential files or network setup. Failure releases acquired resources. Close each successful host. |
| `host.RuntimeCapabilities()` | Read capability truth through the host's loaded binding. | Copied snapshot plus bridge error. | Serialized with transport apply/close; valid only while open. |
| `host.TCPConnectionConfig()` | Read effective mode, tuning values, and explicit/default provenance. | Copied `RuntimeTCPConnectionConfigSnapshot`. | Serialized with apply/close, synchronous, open-host only. Availability of modes/tuning follows capabilities. |
| `host.TCPSecurityInfo()` | Read active non-secret mode, generation, credential ID, protocol/verification metadata, validity, and fingerprint. | Copied `RuntimeTCPSecurityInfoSnapshot`. | Excludes paths, PEM, keys, tokens, and raw diagnostics. Serialized with apply/close. TLS fields depend on effective capabilities. |
| `host.StartupConfig()` | Read Core's accepted startup values, including the connection strategy, monitor and defaulted groups. | Copied `RuntimeStartupConfigSnapshot` and error. | Call on an open host and check the error before reading the snapshot. |
| `host.NetworkConfig()` | Inspect accepted listener policy and endpoints. | Copied `RuntimeNetworkSnapshot` and error. | `ExplicitPolicy` distinguishes an explicit network mode from Core's default. |
| `host.StartupTCPSecurityResult()` | Inspect explicit startup security apply. | `(result, false)` when no spec was selected. | Copied non-secret value, non-blocking, valid after close. |
| `host.ApplyTCPConnectionStrategy(spec)` | Attempt an apply and return the state remaining after it. Optional tuning uses pointer fields; nil means absent. | Structured result plus bridge/conversion error. Native policy rejection is a result, not a Go error. | Serialized and atomic. A started host normally returns `BadState` and preserves active config because connection mode is startup-only. |
| `host.ApplyTCPSecurity(spec)` | Apply startup-shaped security or reload a strictly newer generation in the same live TLS/mTLS mode. | Structured result plus bridge/conversion error. | Credential strings are borrowed only for the synchronous call and freed afterward. Failed/stale reload preserves active generation. File I/O may block. TLS/mTLS/reload are capability-gated. |
| `connectionResult.Applied()` / `securityResult.Applied()` | Test native status `OK`. | Boolean; `Changed` remains separate. | Pure copied-value operation. A successful no-op can be applied without changing state. |
| `TransportABISizes()` | Expose compiled cgo sizes for conformance diagnostics/tests. | Eleven ABI block sizes. | Pure process-local metadata. It does not prove execution on another OS/architecture. |

## Specs And Defaults

`RuntimeNetworkConfig` defaults to `EMBEDDED`, which owns no listener and needs
no port. `OUTBOUND_ONLY` also owns no listener. `NETWORK_NODE` requires both a
bind endpoint and a non-wildcard advertise endpoint. `LocalRouteDefault(...)`
uses port `0` because a local route is process-owned rather than a loopback TCP
endpoint.

When the optional connection group is supplied, its
`RuntimeTCPConnectionStrategySpec.Mode` zero value explicitly selects
`PER_EXCHANGE`. Omitting the whole group instead asks Core for its current
`MULTIPLEXED` default; the connector does not turn omission into a zero-value
spec. `MaxConnections`,
`MaxRequestsPerConnection`, and `IdleTimeoutMillis` are pointers: nil omits the
field; a non-nil zero is an explicit value that core validation may reject.

`RuntimeTCPSecuritySpec` zero value is plaintext with graceful reload,
generation zero, and no credential fields. TLS/mTLS requires file-backed CA,
certificate, and private-key paths, a positive generation, and a non-secret
credential ID. Credential values in plaintext mode are forwarded for stable
core rejection rather than discarded. Strings containing NUL are rejected at
the Go/C boundary.

See the canonical [connection strategy guide](https://github.com/phuong-tran/coakka-samples/blob/main/docs/coakka-runtime/reference/connection-strategies.md)
for `PER_EXCHANGE`, `BOUNDED_POOL`, `PERSISTENT_SINGLE_FLIGHT`, and
`MULTIPLEXED` behavior, defaults, edition matrix, and tuning availability.

## TLS Reload

```go
result, err := host.ApplyTCPSecurity(coakka.RuntimeTCPSecuritySpec{
	Mode:                    coakka.RuntimeTCPSecurityTLS,
	CredentialGeneration:    2,
	CredentialID:            "orders-edge-2026-08-b",
	CACertificateFile:       "/run/secrets/coakka/ca.pem",
	IdentityCertificateFile: "/run/secrets/coakka/tls.crt",
	PrivateKeyFile:          "/run/secrets/coakka/tls.key",
})
if err != nil {
	return err
}
if !result.Applied() {
	return fmt.Errorf(
		"reload rejected: %s; active generation=%d",
		result.ReasonName,
		result.ActiveSecurity.CredentialGeneration,
	)
}
```

The caller owns path strings and host secret lifecycle. The runtime loads and
validates material during the synchronous apply, then atomically publishes an
immutable TLS context. It never returns secret paths or bytes through public
snapshots.

See the canonical [TLS/mTLS guide](https://github.com/phuong-tran/coakka-samples/blob/main/docs/coakka-runtime/reference/tls-and-mtls.md)
for deployment examples, credential requirements, rotation and handshake failures.

## Errors, Platforms, And Troubleshooting

Structured rejections preserve status, stable reason/name, validation
code/field/range, runtime state, `Changed`, and the active snapshot. The dynamic
runtime module remains loaded for process lifetime so native static registries
are not torn down and registered twice across sequential host lifecycles.

The Go application embeds and verifies its target image on macOS ARM64,
Linux ARM64 or x64, or Windows ARM64 or x64. All five images include TLS and
mTLS. See the [build requirements](README.md#build-requirements) for the
toolchain and operating system requirements. Use
[common troubleshooting](https://github.com/phuong-tran/coakka-samples/blob/main/docs/coakka-runtime/operations/troubleshooting.md)
for loader, OS/CPU, dependency, certificate, Gatekeeper, Authenticode, digest,
and signing status. Publisher signing is currently absent.
Contact `gabrielgun1983@gmail.com` or use the public issue tracker.
