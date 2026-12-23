{{$p := package "pypi" "urnetwork" -}}
{{if $p.Live}}{{template "published" $p}}{{else}}{{template "unpublished" $p}}{{end}}

**Don't install `urnetwork-sdk` from PyPI.** URnetwork didn't publish it, although it calls itself our official SDK.
{{if $p.Live}}
## Install with the native package manager

```sh
{{$p.InstallCommand}}
```

Python code imports `urnetwork`. The examples pin the version in their `requirements.txt`.
{{end}}
## GitHub and local builds

```sh
git clone https://github.com/urnetwork/sdk
{{template "local-version" $p}}make -C sdk/python package
pip install sdk/python/dist/artifacts/*.whl
```

{{if $p.Live}}`SDK_PACKAGE_VERSION` gives your build the version that the examples pin.{{else}}Python code imports `urnetwork`.{{end}} {{template "native-build"}}

For source development at a pinned commit: `pip install 'urnetwork @ git+https://github.com/urnetwork/sdk.git@<commit>#subdirectory=python'` requires Go/C tools and resolvable Go dependencies. It installs from our repository, not from PyPI. Standalone source archives fail explicitly without a staged runtime.
