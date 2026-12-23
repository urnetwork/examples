{{template "c-packages"}}
## GitHub and local builds

Clone sdk and run `make -C sdk/cgo package check-package`. The archive it builds provides `find_package(urnetwork CONFIG REQUIRED)` and the `urnetwork::sdk` target. C and C++ share the package. Install the nlohmann/json dependency for the generated C++ convenience classes.
