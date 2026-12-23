{{$p := package "maven" "io.ur:urnetwork" -}}
{{if $p.Live}}{{template "published" $p}}

## Install with the native package manager

```kotlin
{{$p.InstallCommand}}
```

Add `mavenCentral()` to the Gradle repositories. Desktop Java and Kotlin share one JAR. Android uses [its own package](../android/README.md).{{else}}{{template "unpublished" $p}} Desktop Java and Kotlin share one JAR. Android uses [its own package](../android/README.md).{{end}}

## GitHub and local builds

```sh
git clone https://github.com/urnetwork/sdk
make -C sdk/kotlin
mvn install:install-file -Dfile=sdk/java/dist/artifacts/urnetwork-{{$p.PinUntilLive}}.jar -DpomFile=sdk/java/dist/artifacts/urnetwork-{{$p.PinUntilLive}}.pom
```

This puts `{{$p.Name}}:{{$p.PinUntilLive}}` in Maven Local, which the examples search before Maven Central. {{if $p.Live}}Add `-PsdkVersion={{$p.PinUntilLive}}` to each Gradle command to use it in an example.{{else}}The examples ask for that version.{{end}} {{template "native-build"}}
