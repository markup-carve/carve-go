# Go API reference

The package embeds `internal/wasm/carve.wasm`, a `carve call` WASI command built from the carve-rs commit in `internal/wasm/REV`. wazero runs it without cgo or a JavaScript host. The artifact digest is in `internal/wasm/carve.wasm.sha256`. See the [development guide](development.md) to rebuild or test the engine.

## Rendering and options

`ToHTML` renders Carve to HTML. Use `ToHTMLContext` for cancellation or a deadline, or `ToHTMLOptions` to set render options. Calls are safe across goroutines. `Render` selects a writer target; `ToHTMLStatic` selects static HTML. `RenderWithDiagnostics` returns HTML and diagnostics.

The default escapes raw HTML and applies the engine's URL policy. Set `Options.RawHTML` only for trusted source. `Options.URLPolicy` selects an allow or deny list of URL schemes. `Options.Mode` accepts `interactive` or `static`. `Options.Profile`, `HeadingIDs`, `HeadingShift` (0 through 5, added to each heading level), `Symbols`, `StrictLosses`, `Roundtrip`, and `SourceLines` pass through to the engine.

`Options.Extensions` selects names from `StandardExtensions`, including `carve.details`, `carve.mathBlock`, `carve.glossary`, `carve.tabs`, and the `carve.fencedRender.*` diagram extensions. `Options.Renderers` maps an extension name to `"standard"` to use its standard renderer. Host extensions require host code, which the WASI JSON boundary cannot carry.

## Trees, writers, and imports

`Parse`, `RenderTree`, `Lint`, `RenderWithIncludes`, `WriteTree`, `Format`, and `ImportDocument` use public JSON calls. `EncodeTree`, `DecodeTree`, `ValidateTree`, and `IncludeDependencies` expose other tree calls. `Call` accepts another public tooling call without a typed helper. Trees use the Carve 0.2 AST schema; diagnostic ranges use UTF-8 byte offsets.

A call the engine refuses returns an `*EngineError`. `Name` and `Category` identify the error. `Option`, `Path`, and `Reason` locate a refused option or tree field, and `Diagnostics` lists the losses of a refused render or write.

`Lint` runs the catalog rules that are on by default. Style checks such as `heading-marker-mixed` and `table-column-arity` are off by default; turn one on with `LintOptions{Rules: map[string]string{"heading-marker-mixed": "on"}}`.

`WriteTree` accepts `WriteOptions{AlignTables}` for tree writer settings. Source normalization belongs to `Format`, not `WriteTree`. `Write` takes source and a target: HTML applies render options, while other targets reject options their writers cannot read. The writer targets are HTML, canonical Carve (`ToCarve` and `Format`), Markdown (`ToMarkdown`), plain text (`ToPlainText`), and ANSI (`ToANSI`).

`FromHTML` returns an `importDocument` record with a tree, source, and diagnostics. `ImportDocument` also accepts `gfm`, `markdown` (CommonMark), and `djot`. `FromMarkdown` imports GitHub Flavored Markdown. These importers are outside the Carve 0.2 specification. `ImportDocumentWithOptions` passes options such as `rawHtml`, `adapter`, `strictLosses`, and the HTML node budget `maxNodes` to the engine.

## Includes and untrusted input

`RenderWithIncludes` and `Lint` with an `Include` expand files under a read-only mounted root. `Include.Root` and `Include.SourcePath` must be absolute; the source path must lie inside the root. The guest sees only the mounted root. Includes also expand when `Options.Extensions` is set. An included-file diagnostic carries its `File` and byte `Range`, without an include chain. `SelectIncludeRegion` returns the content line range of a named region.

Use a context to bound work on untrusted input. Keep `RawHTML` disabled unless the input is trusted, and choose a suitable profile. Treat symbol values as trusted configuration, not user input. Only enable file inclusion for document trees you control.
