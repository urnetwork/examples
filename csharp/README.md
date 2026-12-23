# C# SDK installation

The managed wrapper uses P/Invoke and SafeHandle over sdk/cgo. The NuGet package carries native runtime assets; consumers do not need Go.

**Publication status:** published. `URnetwork` 2026.12.22 is on [NuGet](https://www.nuget.org/packages/URnetwork).

## Install with the native package manager

```sh
dotnet add package URnetwork
```

Visual Studio's NuGet UI and Paket use the same public NuGet package. The examples pin the version as `UrSdkVersion` in their project files.

## GitHub and local builds

```sh
git clone https://github.com/urnetwork/sdk
make -C sdk/csharp init
make -C sdk/csharp
```

Then restore an example from the artifact directory before its first build:

```sh
dotnet restore -p:UrSdkVersion=0.0.1-dev.0 --source /absolute/path/to/sdk/csharp/dist/artifacts --source https://api.nuget.org/v3/index.json
```

Pass the same `UrSdkVersion` to `dotnet build`. The build needs the Go and C tools and the sibling repositories the SDK builds from; see the [package plan](https://github.com/urnetwork/sdk/blob/main/PACKAGEMANAGERS.md). NuGet cannot use a Git URL as a package reference.

## Supported platforms

The binding targets .NET 8+ on desktop. Only OS/architecture RIDs present in the package are supported. Native AOT, trimming, single-file publishing and mobile require separate validation.

## Examples

- [Integration](integration/README.md): service provisioning, scoped client credentials and Device lifecycle.
- [Sockets](socket/README.md): TCP/UDP, TLS/DTLS and HTTP client adapters.
- [Messages](messages/README.md): live peer discovery and interoperable text/ACK exchange.
- [Provider](provider/README.md): a provider client of your network with the consent disclaimer, status, payout wallet display and background run.
- [Embed](embed/README.md): URnetwork inside your own app: one scoped client per installation from your backend, the in-app Device, and the installation's data caps; with the backend tool that provisions clients and sets caps.

Apps use `URNETWORK_CLIENT_JWT` and a persisted `URNETWORK_INSTANCE_ID`; only the service backend holds `URNETWORK_ROOT_JWT`. See the [shared contract](../INTEGRATION_CONTRACT.md) and [official networking research](../NETWORK_EXAMPLES.md).

Use an SDK release containing the required APIs. The [package plan](https://github.com/urnetwork/sdk/blob/main/PACKAGEMANAGERS.md) records package names, build outputs and publication gates.

## References

- [NuGet package installation](https://learn.microsoft.com/en-us/nuget/consume-packages/install-use-packages-dotnet-cli) — official package-manager documentation, checked September 14, 2026.
