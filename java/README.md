# Java SDK installation

Desktop Java uses the generated JNA wrapper over sdk/cgo (Java 17+). Android uses the existing gomobile AAR; it is a different artifact.

**Publication status:** `io.ur:urnetwork` isn't published on Maven Central yet. Build it locally as shown below. Android uses [its own package](../android/README.md).

## GitHub and local builds

```sh
git clone https://github.com/urnetwork/sdk
make -C sdk/java
mvn install:install-file -Dfile=sdk/java/dist/artifacts/urnetwork-0.0.1-dev.0.jar -DpomFile=sdk/java/dist/artifacts/urnetwork-0.0.1-dev.0.pom
```

This puts `io.ur:urnetwork:0.0.1-dev.0` in Maven Local. The examples ask for that version. The build needs the Go and C tools and the sibling repositories the SDK builds from; see the [package plan](https://github.com/urnetwork/sdk/blob/main/PACKAGEMANAGERS.md).

Maven and Gradle do not natively consume arbitrary Git dependencies. JitPack support requires a tested root build and is not currently promised.

## Supported platforms

Desktop packages bundle native resources for the supported 64-bit platforms. Android currently builds API 24+ for arm64, arm, and amd64. Keep one Go runtime binding per process.

## Examples

- [Integration](integration/README.md): service provisioning, scoped client credentials and Device lifecycle.
- [Sockets](socket/README.md): TCP/UDP, TLS/DTLS and HTTP client adapters.
- [Messages](messages/README.md): live peer discovery and interoperable text/ACK exchange.
- [Provider](provider/README.md): a provider client of your network with the consent disclaimer, status, payout wallet display and background run.
- [Embed](embed/README.md): URnetwork inside your own app: one scoped client per installation from your backend, the in-app Device, and the installation's data caps; with the backend tool that provisions clients and sets caps.

Apps use `URNETWORK_CLIENT_JWT` and a persisted `URNETWORK_INSTANCE_ID`; only the service backend holds `URNETWORK_ROOT_JWT`. See the [shared contract](../INTEGRATION_CONTRACT.md) and [official networking research](../NETWORK_EXAMPLES.md).

Use an SDK release containing the required APIs. The [package plan](https://github.com/urnetwork/sdk/blob/main/PACKAGEMANAGERS.md) records package names, build outputs and publication gates.

## References

- [Gradle Maven repositories](https://docs.gradle.org/current/userguide/declaring_repositories.html) — official package-manager documentation, checked September 14, 2026.
