{{define "published"}}**Publication status:** published. `{{.Name}}` {{.Version}} is on [{{.Registry}}]({{.Page}}).{{end}}
{{define "unpublished"}}**Publication status:** `{{.Name}}` isn't published on {{.Registry}} yet. Build it locally as shown below.{{end}}
{{define "native-build"}}The build needs the Go and C tools and the sibling repositories the SDK builds from; see the [package plan](https://github.com/urnetwork/sdk/blob/main/PACKAGEMANAGERS.md).{{end}}
{{define "local-version"}}{{if .Live}}SDK_PACKAGE_VERSION={{.Version}} {{end}}{{end}}
{{define "c-packages"}}{{$conan := package "conan" "urnetwork"}}{{$vcpkg := package "vcpkg" "urnetwork" -}}
**Publication status:** {{if $conan.Live}}`urnetwork` {{$conan.Version}} is published on [{{$conan.Registry}}]({{$conan.Page}}).{{else if $vcpkg.Live}}`urnetwork` isn't published on {{$conan.Registry}} yet.{{else}}`urnetwork` isn't published on {{$conan.Registry}} or in {{$vcpkg.Registry}} yet. Build it locally as shown below.{{end}}{{if $vcpkg.Live}} `urnetwork` {{$vcpkg.Version}} is published in [{{$vcpkg.Registry}}]({{$vcpkg.Page}}).{{else if $conan.Live}} It isn't published in {{$vcpkg.Registry}} yet.{{end}}
{{if $conan.Live}}
## Install with Conan

```sh
conan remote add urnetwork {{$conan.Page}}
{{$conan.InstallCommand}}
```

This needs Conan 2.12 or later. For the generated C++ facade, add `-o "urnetwork/*:cpp=True"`, which brings nlohmann/json.
{{end}}{{if $vcpkg.Live}}
## Install with vcpkg

Create `vcpkg-configuration.json` beside your project's `vcpkg.json`. Set the registry's `baseline` to its latest commit, which `git ls-remote {{$vcpkg.Page}} HEAD` prints:

```json
{"default-registry":{"kind":"git","repository":"https://github.com/microsoft/vcpkg","baseline":"<vcpkg commit>"},"registries":[{"kind":"git","repository":"{{$vcpkg.Page}}","baseline":"<latest registry commit>","packages":["urnetwork"]}]}
```

```sh
{{$vcpkg.InstallCommand}}
vcpkg install
```
{{end}}{{end}}
{{define "npm"}}{{$p := package "npm" "urnetwork"}}{{$first := package "npm" "@urnetwork/sdk" -}}
{{if $p.Live}}{{template "published" $p}}{{else}}**Publication status:** the SDK is on npm as [`{{$first.Name}}`]({{$first.Page}}) {{$first.Version}}. Its new name, `urnetwork`, isn't published yet.{{end}}

## Install with the native package manager

```sh
{{if $p.Live}}{{$p.InstallCommand}}{{else}}{{$first.InstallCommand}}{{end}}
```

{{if $p.Live}}`{{$first.Name}}` is the package's earlier name and has the same code.{{else}}This installs the package under the name `urnetwork`, which the examples import.{{end}}{{end}}
