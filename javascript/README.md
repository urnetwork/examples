# JavaScript SDK installation

JavaScript wraps sdk/js (Go/WASM) and uses async Conn objects and Web Streams. It does not load the CGo native library.

**Publication status:** the SDK is on npm as [`@urnetwork/sdk`](https://www.npmjs.com/package/@urnetwork/sdk) 2026.12.22-1131888770. Its new name, `urnetwork`, isn't published yet.

## Install with the native package manager

```sh
npm install urnetwork@npm:@urnetwork/sdk@2026.12.22-1131888770
```

This installs the package under the name `urnetwork`, which the examples import. npm, pnpm, Yarn and Bun all consume the same package.

## GitHub and local builds

npm supports Git dependencies, but this repository's package is under js/. Clone sdk, build the package and install its tarball in an example:

```sh
make -C sdk/js package check-package
npm install /absolute/path/to/sdk/js/release/urnetwork/artifacts/urnetwork-<version>.tgz
```

## Supported platforms

The package loader runs in current browsers and Node; executable Node examples use Node 24+. Sockets use a configured hosted `DeviceRemote`. Messages use a native provider companion through extension RPC. The supplied messaging executable is a Node CLI; browser integrations can supply an extension-owned RPC transport. Bun is an alternative installer; Bun runtime behavior is not separately qualified.

## Examples

- [Integration](integration/README.md): service provisioning, scoped client credentials and Device lifecycle.
- [Sockets](socket/README.md): TCP/UDP, TLS/DTLS and HTTP client adapters.
- [Messages](messages/README.md): live peers, targeted URMS text/ACK messages and offline codec tests through a native companion.
- [Provider](provider/README.md): a provider client of your network through the native companion, with the consent disclaimer, status, payout wallet display and background run.
- [Embed](embed/README.md): URnetwork inside your own app, for its own traffic: your backend provisions one client per installation, puts it in its ACL group and sets its data caps; the app runs a local Device and shows its status.

Apps use `URNETWORK_CLIENT_JWT` and a persisted `URNETWORK_INSTANCE_ID`; only the service backend holds `URNETWORK_ROOT_JWT`. See the [shared contract](../INTEGRATION_CONTRACT.md) and [official networking research](../NETWORK_EXAMPLES.md).

Use an SDK release containing the required APIs. The [package plan](https://github.com/urnetwork/sdk/blob/main/PACKAGEMANAGERS.md) records package names, build outputs and publication gates.

## References

- [npm install](https://docs.npmjs.com/cli/v11/commands/npm-install/) — official package-manager documentation, checked September 14, 2026.
