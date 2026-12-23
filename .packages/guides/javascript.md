{{template "npm"}} npm, pnpm, Yarn and Bun all consume the same package.

## GitHub and local builds

npm supports Git dependencies, but this repository's package is under js/. Clone sdk, build the package and install its tarball in an example:

```sh
make -C sdk/js package check-package
npm install /absolute/path/to/sdk/js/release/urnetwork/artifacts/urnetwork-<version>.tgz
```
