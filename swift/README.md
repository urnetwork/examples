# Swift SDK installation

Swift uses the existing gomobile Apple XCFramework. sdk/swift/Makefile packages that binary; it does not create a new networking implementation.

**Publication status:** the SwiftPM package isn't published yet. Build the XCFramework locally as shown below.

## GitHub and local builds

On macOS with Xcode and Go, clone sdk with `connect`, `glog`, `goidenticons` and `gvisor` next to it, then build the XCFramework:

```sh
make -C sdk/build init_tools
make -C sdk/build build_apple
export URNETWORK_XCFRAMEWORK="$PWD/sdk/build/apple/URnetworkSdk.xcframework"
```

The examples use the framework at `URNETWORK_XCFRAMEWORK` instead of the SwiftPM package. `init_tools` installs the pinned gomobile.

## Supported platforms

iOS 16+ and macOS 13.5+ in the current mobile build: iOS arm64, simulator arm64, macOS arm64/amd64. This package does not provide Linux Swift.

## Examples

- [Integration](integration/README.md): service provisioning, scoped client credentials and Device lifecycle.
- [Sockets](socket/README.md): TCP/UDP, TLS/DTLS and HTTP client adapters.
- [Messages](messages/README.md): live peer discovery and interoperable text/ACK exchange.
- [Provider](provider/README.md): a provider client of your network with the consent disclaimer, status, payout wallet display and background run, on the SDK's C ABI for Windows, macOS and Linux.
- [Embed](embed/README.md): URnetwork inside your own app, for its own traffic: your backend provisions one client per installation, puts it in its ACL group and sets its data caps; the app runs a local Device and shows its status.

Apps use `URNETWORK_CLIENT_JWT` and a persisted `URNETWORK_INSTANCE_ID`; only the service backend holds `URNETWORK_ROOT_JWT`. See the [shared contract](../INTEGRATION_CONTRACT.md) and [official networking research](../NETWORK_EXAMPLES.md).

Use an SDK release containing the required APIs. The [package plan](https://github.com/urnetwork/sdk/blob/main/PACKAGEMANAGERS.md) records package names, build outputs and publication gates.

## References

- [Swift package manifests](https://docs.swift.org/package-manager/PackageDescription/PackageDescription.html) — official package-manager documentation, checked September 14, 2026.
