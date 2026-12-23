{{$p := package "crates" "urnetwork" -}}
{{if $p.Live}}{{template "published" $p}}

## Install with the native package manager

```sh
{{$p.InstallCommand}}
```

This is a library: `cargo install` is not the installation command. Rust code refers to the crate as `urnetwork`. The examples pin the version in their `Cargo.toml`.{{else}}{{template "unpublished" $p}}{{end}}

## GitHub and local builds

```sh
git clone https://github.com/urnetwork/sdk
{{template "local-version" $p}}make -C sdk/rust
```

Then pass the staged crate as a patch to every `cargo` command in an example:

```sh
cargo build --config 'patch.crates-io.urnetwork.path="/absolute/path/to/sdk/rust/dist/project"'
```

{{if $p.Live}}`SDK_PACKAGE_VERSION` gives your build the version that the examples pin; Cargo ignores a patch with another version.{{else}}Rust code refers to the crate as `urnetwork`.{{end}} {{template "native-build"}}

Cargo supports Git dependencies, but the source checkout must first have its runtime prepared with `make -C sdk/rust native` (or explicitly use `URNETWORK_SDK_LIBRARY`).
