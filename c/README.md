# C SDK installation

C consumes sdk/cgo directly. Link the matching URnetworkSdk library and include urnetwork_sdk.h.

**Publication status:** `urnetwork` isn't published on our Conan remote or in our vcpkg registry yet. Build it locally as shown below.

## GitHub and local builds

A Git checkout is source, not an installed C library. Clone sdk and run `make -C sdk/cgo package check-package` to build a host runtime, CMake archive and recipes. The archive provides `find_package(urnetwork CONFIG REQUIRED)` and the `urnetwork::sdk` target. Use `SDK_NATIVE_MANIFEST` to package a prebuilt matrix.

## Supported platforms

Release packaging supports Windows, Linux/glibc and macOS x64/arm64 when their runtimes are present in the manifest. Check the release's native manifest for the exact OS and libc floor.

## Examples

- [Integration](integration/README.md): service provisioning, scoped client credentials and Device lifecycle.
- [Sockets](socket/README.md): TCP/UDP, TLS/DTLS and HTTP client adapters.
- [Messages](messages/README.md): live peer discovery and interoperable text/ACK exchange.
- [Provider](provider/README.md): a provider client of your network with the consent disclaimer, status, payout wallet display and background run.
- [Embed](embed/README.md): URnetwork inside your own app, for its own traffic: your backend provisions one client per installation, puts it in its ACL group and sets its data caps; the app runs a local Device and shows its status.

Apps use `URNETWORK_CLIENT_JWT` and a persisted `URNETWORK_INSTANCE_ID`; only the service backend holds `URNETWORK_ROOT_JWT`. See the [shared contract](../INTEGRATION_CONTRACT.md) and [official networking research](../NETWORK_EXAMPLES.md).

Use an SDK release containing the required APIs. The [package plan](https://github.com/urnetwork/sdk/blob/main/PACKAGEMANAGERS.md) records package names, build outputs and publication gates.

## References

- [vcpkg registries](https://learn.microsoft.com/en-us/vcpkg/consume/git-registries) — official package-manager documentation, checked September 14, 2026.
