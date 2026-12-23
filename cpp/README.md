# C++ SDK installation

C++ consumes sdk/cgo directly. Include urnetwork_sdk.hpp (C++17 and nlohmann/json), or the C header for the manual socket ABI.

**Publication status:** `urnetwork` isn't published on our Conan remote or in our vcpkg registry yet. Build it locally as shown below.

## GitHub and local builds

Clone sdk and run `make -C sdk/cgo package check-package`. The archive it builds provides `find_package(urnetwork CONFIG REQUIRED)` and the `urnetwork::sdk` target. C and C++ share the package. Install the nlohmann/json dependency for the generated C++ convenience classes.

## Supported platforms

Same native platform matrix as C. A C ABI handle is not a POSIX fd or a Winsock SOCKET.

## Examples

- [Integration](integration/README.md): service provisioning, scoped client credentials and Device lifecycle.
- [Sockets](socket/README.md): TCP/UDP, TLS/DTLS and HTTP client adapters.
- [Messages](messages/README.md): live peer discovery and interoperable text/ACK exchange.
- [Provider](provider/README.md): a provider client of your network with the consent disclaimer, status, payout wallet display and background run.
- [Embed](embed/README.md): URnetwork inside your own app, for its own traffic: your backend provisions one client per installation, puts it in its ACL group and sets its data caps; the app runs a local Device and shows its status.

Apps use `URNETWORK_CLIENT_JWT` and a persisted `URNETWORK_INSTANCE_ID`; only the service backend holds `URNETWORK_ROOT_JWT`. See the [shared contract](../INTEGRATION_CONTRACT.md) and [official networking research](../NETWORK_EXAMPLES.md).

Use an SDK release containing the required APIs. The [package plan](https://github.com/urnetwork/sdk/blob/main/PACKAGEMANAGERS.md) records package names, build outputs and publication gates.

## References

- [Conan package installation](https://docs.conan.io/2/reference/commands/install.html) — official package-manager documentation, checked September 14, 2026.
