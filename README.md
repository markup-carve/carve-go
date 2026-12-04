# carve-go

A pure-Go module that renders [Carve](https://markup-carve.github.io/carve/) 0.2 with the [carve-rs](https://github.com/markup-carve/carve-rs) engine.

The package embeds the `carve call` WASI command (`carve.wasm`) built from a pinned carve-rs commit and runs it with wazero, so callers need neither cgo nor a JavaScript host. The Carve 0.1 binding lives on the [`0.1` branch](https://github.com/markup-carve/carve-go/tree/0.1) and its `v0.1.x` tags; [docs/migration.md](docs/migration.md) maps its API to this one.

## Install

```bash
go get github.com/markup-carve/carve-go@v0.2
```

## Usage

```go
import carve "github.com/markup-carve/carve-go"

html, err := carve.ToHTML("# Hello")
```

The 0.2 default escapes raw HTML and applies its URL policy. To allow trusted raw HTML, set `Options.RawHTML` explicitly. `Options.URLPolicy` can add an allow or deny list. `Options.Mode` accepts `interactive` or `static`. `Options.Profile`, `HeadingIDs`, `HeadingShift` (0 to 5, added to every heading level, C2-H-208), and `Symbols` map to the 0.2 option catalog. `Options.Extensions` names the engine's standard extensions (`StandardExtensions`, for example `carve.details`, `carve.mathBlock`, `carve.glossary`, `carve.tabs` and the `carve.fencedRender.*` diagram presets; provisional), and `Options.Renderers` maps one to `"standard"` for its standard renderer. Host extensions take host code, which the WASI JSON boundary has no form for (C2-T-010).

`RenderWithDiagnostics`, `Parse`, `RenderTree`, `Lint`, `RenderWithIncludes`, `WriteTree`, `Format`, and `ImportDocument` use the public 0.2 JSON calls. `EncodeTree`, `DecodeTree`, `ValidateTree`, and `IncludeDependencies` expose the other tree calls. A caller can use `Call` for another public tooling call without waiting for a typed helper. Tree JSON uses the 0.2 AST schema and diagnostic ranges use UTF-8 byte offsets. Include roots and source paths must be absolute; the WASI guest sees only the mounted root. `WriteTree` accepts `WriteOptions` for format settings. `ImportDocumentWithOptions` passes import options such as `rawHtml`, `adapter` and `strictLosses` to the engine; `maxNodes`, the HTML node budget (C2-M-114), needs the 0.2.0 engine pin. `Write` is a source convenience helper: its HTML target applies render options, while other targets refuse options their writer calls cannot read.

The writer registry contains HTML, the canonical Carve writer (`ToCarve`, `Format`), and the Markdown, plain-text and ANSI writers (`ToMarkdown`, `ToPlainText`, `ToANSI`). `FromHTML` imports HTML and returns the `importDocument` record (`tree`, `source`, `diagnostics`). `ImportDocument` also reads `gfm`, `markdown` (CommonMark only) and `djot`, and `FromMarkdown` imports GitHub Flavored Markdown, as the 0.1 importer did. These importers are outside the 0.2 specification (C2-T-003).

`RenderWithIncludes` and `Lint` with an `Include` mount the root read-only into the guest and expand includes there; a 0.2 diagnostic from an included file carries `File` and a byte `Range` but no include chain. Combining includes with `Options.Extensions` does not expand yet (carve-rs#4352).

## Engine provenance

The embedded bytes are in `internal/wasm/carve.wasm`. `REV` pins the exact carve-rs commit, and `carve.wasm.sha256` records the artifact hash. To rebuild, check out that commit in a clean carve-rs clone and run `CARVE_RS=/path/to/carve-rs ./build-wasm.sh`. The source checkout needs the WASI target and Rust toolchain. Go users need neither Rust nor a WASI runtime outside wazero.

## Development

Engine rebuilds, tests and release checks are in the [development guide](docs/development.md).
