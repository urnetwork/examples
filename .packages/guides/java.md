{{$p := package "maven" "io.ur:urnetwork" -}}
{{if $p.Live}}{{template "published" $p}}

## Install with the native package manager

```kotlin
{{$p.InstallCommand}}
```

Maven: add the same coordinates as a dependency. Gradle repositories must include `mavenCentral()`. Android uses [its own package](../android/README.md).{{else}}{{template "unpublished" $p}} Android uses [its own package](../android/README.md).{{end}}

## GitHub and local builds

```sh
git clone https://github.com/urnetwork/sdk
make -C sdk/java
mvn install:install-file -Dfile=sdk/java/dist/artifacts/urnetwork-{{$p.PinUntilLive}}.jar -DpomFile=sdk/java/dist/artifacts/urnetwork-{{$p.PinUntilLive}}.pom
```

This puts `{{$p.Name}}:{{$p.PinUntilLive}}` in Maven Local. {{if $p.Live}}Add `-Durnetwork.sdk.version={{$p.PinUntilLive}}` to each Maven command to use it in an example.{{else}}The examples ask for that version.{{end}} {{template "native-build"}}

Maven and Gradle do not natively consume arbitrary Git dependencies. JitPack support requires a tested root build and is not currently promised.
