# Go Release Notes

## 3.4.1

Adopts Core 3.4 build `2af7d7bbff82400ef7a4193ea74e764c67c8e5e8`, ABI 1, across
the five native targets. Core keeps the original deadline across eligible
failover and isolates late replies to the expired stream on multiplexed TCP.
The Go module path and application-facing API stay compatible.

## 3.3.2

Refreshes the Go package README and release guidance. The bundled Core 3.3
build remains `16bdd692faf918d1a959c073ad20318392659f4b`, ABI 1. The application-facing API and five native images are unchanged.

## 3.3.1

Go module `github.com/phuong-tran/coakka-runtime-go/v3` at tag `v3.3.1`
adopts Core 3.3, build `16bdd692faf918d1a959c073ad20318392659f4b`, ABI 1.
All five native images include TCP TLS/mTLS, File Lane and Stream Lane.
Linux ARM64 and x64 require glibc 2.36. The Go API and Core's accepted
defaults carry forward from 3.2.1.

Go keeps the security configuration pinned while Core creates an ordinary or
owned File Lane or Stream Lane. Both successful creation and a Core refusal
return through the Go API when the caller supplies TLS or mTLS settings.

## 3.2.1

This version uses Runtime Core 3.2, commit `f9e5a632d2d046a5b4e89d5ce0c9042aee5c7b45`,
and ABI 1. The existing connector API and package coordinate carry
forward from 3.0.0. Core 3.2 retains native address validation and interruptible Windows
shutdown under host-pipe pressure. The release also removes a private
diagnostic from the packaged native libraries.

## 3.0.0 — 2026-10-30

Released 2026-10-30 as github.com/phuong-tran/coakka-runtime-go/v3 at v3.0.0.
Update the old v1 import and module requirement to /v3, then rebuild using the
current configuration, status and request APIs.

AUTO, MULTIPLEXED and monitoring-off remain the defaults. Application handlers
and business rules remain application-owned.

The package supports macOS ARM64, Linux ARM64/x64 and Windows ARM64/x64.
Go 1.22.12+ is the baseline on four targets; Windows ARM64 uses Go 1.25.5+.
Follow the package guide for build prerequisites.

See the [Runtime 3.0.0 changelog](https://github.com/phuong-tran/coakka-samples/blob/main/docs/coakka-runtime/CHANGELOG.md) and
[Go publication receipt](https://github.com/phuong-tran/coakka-samples/blob/main/docs/coakka-runtime/releases/2026-10-30-go-runtime-3.0.0-github.md)
for migration, platform scope and installation checks. This main-branch
documentation correction does not change existing tags or release downloads.
