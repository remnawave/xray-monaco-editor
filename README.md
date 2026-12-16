# Xray Config Validator (xray-online)

Parse and validate xray's JSON configuration in your browser.

The basic idea is: Many GUI clients do not provide good error messages if a
JSON config fails to load. Users don't want to run the core directly to find
the error message. Therefore, let's use a browser tool in the style of
jsonlint.com. 

[Try it out here](https://remnawave.github.io/xray-monaco-editor/)

Because some configuration validation happens after parsing, some mistakes are
not caught, only most typing mistakes. If you find an obvious gap that bothers
you, raise an issue.

## Contributing

xray-online uses a patched version of xray-core compiled to WASM. The build process is entirely driven through the `Makefile`. A POSIX shell is recommended, WSL is probably mandatory on Windows.

Run these commands from the repository root with Go 1.27 and Node.js 22 installed.

- `make -C go main.wasm` builds the optimized validator.
- `make -C go test-wasm build` tests the browser API in Node.js and moves the module, Go runtime and schemas to `public/`.
- `make -C go dev-lite` downloads a prebuilt module instead.

The build uses native `wasm-opt` when available (tested with Binaryen 125).
Otherwise it runs the slower npm version through `npx`.

When updating Xray, review `go/overlay.go`. It keeps the protobuf schemas and
configuration helpers used by `infra/conf` and excludes the proxy runtimes.
Mixed files are filtered at build time using the Go parser. The original
patched checkout stays intact.
