# TypeScript SDK installation

TypeScript uses sdk/js. Conn provides typed async reads/writes and Web Streams adapters; the Device exposes dial, dialTls and Direct Sockets constructors through directSockets.

**Publication status:** the SDK is on npm as [`@urnetwork/sdk`](https://www.npmjs.com/package/@urnetwork/sdk) 2026.12.22-1131888770. Its new name, `urnetwork`, isn't published yet.

## Install with the native package manager

```sh
npm install urnetwork@npm:@urnetwork/sdk@2026.12.22-1131888770
```

This installs the package under the name `urnetwork`, which the examples import. It is the same package as for JavaScript and includes the TypeScript declarations. No separate @types package is needed. pnpm, Yarn and Bun are alternative installers.

## GitHub and local builds

Build the npm tarball from an sdk checkout as the [JavaScript guide](../javascript/README.md#github-and-local-builds) shows.

## Supported platforms

The typed Node programs use Node 24+. Sockets use a hosted `DeviceRemote`; messages use a provider-capable native companion through extension RPC. The same SDK supplies browser types; the adjacent JavaScript socket directory includes the executable browser program.

## Examples

- [Integration](integration/README.md): service provisioning, scoped client credentials and Device lifecycle.
- [Sockets](socket/README.md): TCP/UDP, TLS/DTLS and HTTP client adapters.
- [Messages](messages/README.md): live peers, targeted URMS text/ACK messages and offline codec tests through a native companion.
- [Provider](provider/README.md): a provider client of your network through the native companion, with the consent disclaimer, status, payout wallet display and background run.
- [Embed](embed/README.md): URnetwork inside your own app, for its own traffic: your backend provisions one client per installation, puts it in its ACL group and sets its data caps; the app runs a local Device and shows its status.
- [Hosted proxies](hosted-proxy/README.md): hosted proxies with unique exit IPs (Pro), reached over HTTPS and SOCKS5 with undici and socks-proxy-agent; no SDK needed.

Apps use `URNETWORK_CLIENT_JWT` and a persisted `URNETWORK_INSTANCE_ID`; only the service backend holds `URNETWORK_ROOT_JWT`. See the [shared contract](../INTEGRATION_CONTRACT.md) and [official networking research](../NETWORK_EXAMPLES.md).

Use an SDK release containing the required APIs. The [package plan](https://github.com/urnetwork/sdk/blob/main/PACKAGEMANAGERS.md) records package names, build outputs and publication gates.

## References

- [npm install](https://docs.npmjs.com/cli/v11/commands/npm-install/) — official package-manager documentation, checked September 14, 2026.
