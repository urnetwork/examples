{{$p := package "swiftpm" "https://github.com/urnetwork/sdk-swift" -}}
**Publication status:** {{if $p.Live}}published. The SwiftPM package is at version {{$p.Version}} in [urnetwork/sdk-swift]({{$p.Page}}).

## Install with the native package manager

```swift
{{$p.InstallCommand}}
```

Add the `URnetworkSdk` product to your target (`.product(name: "URnetworkSdk", package: "sdk-swift")`) and `import URnetworkSdk`. In Xcode, use File → Add Package Dependencies and the same repository URL. The package also carries a Carthage binary specification, `URnetworkSdk.json`. Both use the same XCFramework.{{else}}the SwiftPM package isn't published yet. Build the XCFramework locally as shown below.{{end}}

## GitHub and local builds

On macOS with Xcode and Go, clone sdk with `connect`, `glog`, `goidenticons` and `gvisor` next to it, then build the XCFramework:

```sh
make -C sdk/build init_tools
make -C sdk/build build_apple
export URNETWORK_XCFRAMEWORK="$PWD/sdk/build/apple/URnetworkSdk.xcframework"
```

The examples use the framework at `URNETWORK_XCFRAMEWORK` instead of the SwiftPM package. `init_tools` installs the pinned gomobile.
