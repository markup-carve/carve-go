# Go API reference

The package embeds `internal/wasm/carve.wasm`, a `carve call` WASI command built from the carve-rs commit in `internal/wasm/REV`. wazero runs it without cgo or a JavaScript host. The artifact digest is in `internal/wasm/carve.wasm.sha256`. See the [development guide](development.md) to rebuild or test the engine.

## Rendering and options

`ToHTML` renders Carve to HTML. Use `ToHTMLContext` for cancellation or a deadline, or `ToHTMLOptions` to set render options. Calls are safe across goroutines. `Render` selects a writer target; `ToHTMLStatic` selects static HTML. `RenderWithDiagnostics` returns HTML and diagnostics. With `StrictLosses`, the helpers that return only a string fail on a loss, while `RenderWithDiagnostics` and `RenderWithIncludes` return empty output and report the loss as a diagnostic with severity `error`.

The default escapes raw HTML and applies the engine's URL policy. Set `Options.RawHTML` only for trusted source. `Options.URLPolicy` selects an allow or deny list of URL schemes. `Options.Mode` accepts `interactive` or `static`. `Options.Profile`, `HeadingIDs`, `HeadingShift` (0 through 5, added to each heading level), `Symbols`, `StrictLosses`, `Roundtrip`, and `SourceLines` pass through to the engine.

`Options.Extensions` selects names from `StandardExtensions`, including `carve.details`, `carve.mathBlock`, `carve.glossary`, `carve.tableChart`, `carve.tabs`, and the `carve.fencedRender.*` diagram extensions. With its standard renderer, `carve.tableChart` draws a chart from a pipe table with the attribute `chart=bar`, `chart=line` or `chart=pie`; like the `chart` fence, it writes data for Chart.js, which your page has to load. `Options.Renderers` maps an extension name to `"standard"` to use its standard renderer. Host extensions require host code, which the WASI JSON boundary cannot carry.

## Trees, writers, and imports

`Parse`, `RenderTree`, `Lint`, `RenderWithIncludes`, `WriteTree`, `Format`, and `ImportDocument` use public JSON calls. `EncodeTree`, `DecodeTree`, `ValidateTree`, and `IncludeDependencies` expose other tree calls. `Call` accepts another public tooling call without a typed helper. Trees use the Carve 0.2 AST schema; diagnostic ranges use UTF-8 byte offsets.

A source may hold invalid UTF-8. Each maximal invalid part reads as one U+FFFD, and positions still count the bytes you passed. Such a source takes two to five times as long as valid text. Above 1 MiB, positions count each U+FFFD as three bytes instead. `Call` encodes a request as it is: pass such a source as `sourceBytes`, a list of integers such as `[]int`, not as `source` or `[]byte`. `importDocument` takes text only.

A call the engine refuses returns an `*EngineError`. `Name` and `Category` identify the error. `Option`, `Path`, and `Reason` locate a refused option or tree field, and `Diagnostics` lists the losses of a refused render or write.

`Lint` runs the catalog rules that are on by default. Style checks such as `heading-marker-mixed` and `table-column-arity` are off by default; turn one on with `LintOptions{Rules: map[string]string{"heading-marker-mixed": "on"}}`. Set `LintOptions.Extensions` to the names you render with; otherwise a link to an anchor that an extension writes, such as a glossary, is reported as broken.

`WriteTree` accepts `WriteOptions{AlignTables}` for tree writer settings. Source normalization belongs to `Format`, not `WriteTree`. `Write` takes source and a target: HTML applies render options, Markdown reads only `HeadingShift`, and the other targets reject options. `Render` with `OutputCarve` formats the source and reads only `Extensions`. `Write` and `Format` return an error when Carve source cannot spell the document; `WriteTree` returns the output with its diagnostics instead. The writer targets are HTML, canonical Carve (`ToCarve` and `Format`), Markdown (`ToMarkdown`), plain text (`ToPlainText`), and ANSI (`ToANSI`).

`FromHTML` returns an `importDocument` record with a tree, source, and diagnostics. `ImportDocument` also accepts `gfm`, `markdown` (CommonMark), `djot`, and `bbcode`. `FromMarkdown` imports GitHub Flavored Markdown. These importers are outside the Carve 0.2 specification. `ImportDocumentWithOptions` passes options such as `rawHtml`, `adapter`, `strictLosses`, and the HTML node budget `maxNodes` to the engine.

## Includes and untrusted input

`RenderWithIncludes` and `Lint` with an `Include` expand files under a read-only mounted root. `Include.Root` and `Include.SourcePath` must be absolute; the source path must lie inside the root. The guest sees only the mounted root. One expansion reads at most 1,000 includes; later ones stay unexpanded and report `include-budget`. Includes also expand when `Options.Extensions` is set. An included-file diagnostic carries its `File` and byte `Range`, without an include chain. `SelectIncludeRegion` returns the content line range of a named region.

Use a context to bound work on untrusted input. Keep `RawHTML` disabled unless the input is trusted, and choose a suitable profile. Treat symbol values as trusted configuration, not user input. Only enable file inclusion for document trees you control.
