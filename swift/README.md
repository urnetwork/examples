# Swift SDK installation

Swift uses the existing gomobile Apple XCFramework. sdk/swift/Makefile packages that binary; it does not create a new networking implementation.

**Publication status:** not yet published: the SwiftPM package (`https://github.com/urnetwork/sdk-swift`) and the `URnetworkSdk` pod. Its first publication comes with the next nightly that carries the stable SDK packages; until then, build the local package below. Stable releases use the app's release version (for example `2026.11.22`); nightlies use the prerelease form `2026.11.22-1105365180`.

## Install with the native package manager

```swift
.package(url: "https://github.com/urnetwork/sdk-swift", exact: "<version>")
```

Add the `URnetworkSdk` product to your target (`.product(name: "URnetworkSdk", package: "sdk-swift")`) and `import URnetworkSdk`. In Xcode, use File → Add Package Dependencies and the same repository URL. CocoaPods: `pod 'URnetworkSdk', '<version>'`. The package also carries a Carthage binary specification, `URnetworkSdk.json`. All of them use the same XCFramework.

## Supported platforms

iOS 16+ and macOS 13.5+ in the current mobile build: iOS arm64, simulator arm64, macOS arm64/amd64. This package does not provide Linux Swift.

## GitHub and local builds

SwiftPM requires Package.swift at the repository root. The proposed sdk-swift repository is the small binary distribution. For development run `make -C sdk/swift` and use sdk/swift/dist/package; the referenced immutable XCFramework URL must exist before publishing that package.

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
