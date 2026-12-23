{{template "c-packages"}}
## GitHub and local builds

A Git checkout is source, not an installed C library. Clone sdk and run `make -C sdk/cgo package check-package` to build a host runtime, CMake archive and recipes. The archive provides `find_package(urnetwork CONFIG REQUIRED)` and the `urnetwork::sdk` target. Use `SDK_NATIVE_MANIFEST` to package a prebuilt matrix.
