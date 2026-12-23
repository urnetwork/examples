{{$p := package "nuget" "URnetwork" -}}
{{if $p.Live}}{{template "published" $p}}

## Install with the native package manager

```sh
{{$p.InstallCommand}}
```

Visual Studio's NuGet UI and Paket use the same public NuGet package. The examples pin the version as `UrSdkVersion` in their project files.{{else}}{{template "unpublished" $p}}{{end}}

## GitHub and local builds

```sh
git clone https://github.com/urnetwork/sdk
make -C sdk/csharp init
make -C sdk/csharp
```

Then restore an example from the artifact directory before its first build:

```sh
dotnet restore{{if $p.Live}} -p:UrSdkVersion={{$p.PinUntilLive}}{{end}} --source /absolute/path/to/sdk/csharp/dist/artifacts --source https://api.nuget.org/v3/index.json
```

{{if $p.Live}}Pass the same `UrSdkVersion` to `dotnet build`.{{else}}The examples ask for the local package's version, `{{$p.PinUntilLive}}`.{{end}} {{template "native-build"}} NuGet cannot use a Git URL as a package reference.
