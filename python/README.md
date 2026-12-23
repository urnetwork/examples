# Python SDK installation

Python uses ctypes over sdk/cgo. Platform wheels contain the matching native library and do not require Go, a compiler, or a custom library search path.

**Publication status:** published. `urnetwork` 2026.12.22 is on [PyPI](https://pypi.org/project/urnetwork/).

**Don't install `urnetwork-sdk` from PyPI.** URnetwork didn't publish it, although it calls itself our official SDK.

## Install with the native package manager

```sh
pip install urnetwork
```

Python code imports `urnetwork`. The examples pin the version in their `requirements.txt`.

## GitHub and local builds

```sh
git clone https://github.com/urnetwork/sdk
SDK_PACKAGE_VERSION=2026.12.22 make -C sdk/python package
pip install sdk/python/dist/artifacts/*.whl
```

`SDK_PACKAGE_VERSION` gives your build the version that the examples pin. The build needs the Go and C tools and the sibling repositories the SDK builds from; see the [package plan](https://github.com/urnetwork/sdk/blob/main/PACKAGEMANAGERS.md).

For source development at a pinned commit: `pip install 'urnetwork @ git+https://github.com/urnetwork/sdk.git@<commit>#subdirectory=python'` requires Go/C tools and resolvable Go dependencies. It installs from our repository, not from PyPI. Standalone source archives fail explicitly without a staged runtime.

## Supported platforms

Python 3.10+, on the OS/architecture of an available wheel. Linux tags state the glibc floor; current cross-builds target glibc 2.35. Do not assume Alpine/musl compatibility.

## Examples

- [Integration](integration/README.md): service provisioning, scoped client credentials and Device lifecycle.
- [Sockets](socket/README.md): TCP/UDP, TLS/DTLS and HTTP client adapters.
- [Messages](messages/README.md): live peer discovery and interoperable text/ACK exchange.
- [Provider](provider/README.md): a provider client of your network with the consent disclaimer, status, payout wallet display and background run.
- [Embed](embed/README.md): URnetwork inside your own app, for its own traffic: your backend provisions one client per installation, puts it in its ACL group and sets its data caps; the app runs a local Device and shows its status.
- [Hosted proxies](hosted-proxy/README.md): hosted proxies with unique exit IPs (Pro), reached over HTTPS and SOCKS5 with Requests; no SDK needed.

Apps use `URNETWORK_CLIENT_JWT` and a persisted `URNETWORK_INSTANCE_ID`; only the service backend holds `URNETWORK_ROOT_JWT`. See the [shared contract](../INTEGRATION_CONTRACT.md) and [official networking research](../NETWORK_EXAMPLES.md).

Use an SDK release containing the required APIs. The [package plan](https://github.com/urnetwork/sdk/blob/main/PACKAGEMANAGERS.md) records package names, build outputs and publication gates.

## References

- [pip VCS installation](https://pip.pypa.io/en/stable/topics/vcs-support/) — official package-manager documentation, checked September 14, 2026.
