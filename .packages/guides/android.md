{{$p := package "maven" "io.ur:urnetwork-android" -}}
{{if $p.Live}}{{template "published" $p}}

## Install with the native package manager

```kotlin
{{$p.InstallCommand}}
```

Add `mavenCentral()` to the Gradle repositories.{{else}}{{template "unpublished" $p}}{{end}}

## GitHub and local builds

Clone sdk with `connect`, `glog`, `goidenticons` and `gvisor` next to it, install the pinned gomobile and checksec with `make -C sdk/build init_tools`, then run `make -C sdk/build build_android` with `ANDROID_NDK_HOME` set to an Android NDK. The build writes `sdk/build/android/URnetworkSdk.aar`; reference it from Gradle with `implementation(files("/absolute/path/to/URnetworkSdk.aar"))`.
