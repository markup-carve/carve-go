# Changelog

Notable changes to `github.com/markup-carve/carve-go`.

The parser and renderer are carve-rs, compiled to `wasm32-wasip1` and committed
as `internal/wasm/carve.wasm`; `internal/wasm/REV` records which carve-rs commit
produced those bytes. An engine rebuild can therefore change rendering without a
line of Go changing, so rebuilds get an entry of their own.

## [Unreleased]

## [0.2.4] - 2026-12-31

Built on carve 0.2.4 (#158). The embedded WASI engine comes from carve-rs
0.2.4 at `0e34552c173f74bffe4101b59b3ee16525fe2f54`.

### Breaking

- One expansion reads at most 1,000 includes. Later ones stay unexpanded, and the result reports `include-budget`. Split a document that needs more (#158).
- `LintOptions.Rules` accepts lint codes only. A parse code such as `include-not-found` returns an option error, so remove such codes (#158).
- `WriteTree` refuses `AlignTables` for every target except `carve`, which is the only one that reads it. Leave it off for the other targets (#158).

### Fixes

- A straight quote behind a colon or an equals sign closes when a space, the end of the text or closing punctuation follows, so `"Note:"` ends in a closing quote. Re-check pinned HTML. In `ext=".crv"` the first quote now closes too; put such a value in a code span (#158).
- A tab panel carries the id, classes and other attributes of its tab (#158).
- Writing, importing and exporting keep more of a document and report what they cannot keep. Escapes change in places, so re-check pinned `Format` and `ToCarve` output (#158).
- A line break in a pipe table cell is written as a continuation row (#158).
- A tree nested too deep for the engine returns an `EngineError` from the tree calls. A very deep one used to crash the engine (#158).
- `ToHTMLOptions`, `Render` and `Write` return the engine's `CarveRenderError` when `StrictLosses` refuses a document. They used to return an empty string without an error (#153).
- `Write` with the `carve` target returns a `CarveWriteError` when Carve source cannot spell the document. It used to return source that reads back as another document. `WriteTree` still returns the output with its diagnostics (#153).
- `RenderWithIncludes` works with `HeadingShift`, and the Markdown target reads that option in `Render`, `Write` and `RenderWithIncludes` (#153).
- `Render` with `OutputCarve` reads `Extensions` and returns an error for any other option. It used to ignore all of them (#153).
- A source with invalid UTF-8 keeps its text and its byte positions: each invalid part becomes one U+FFFD. Above 1 MiB, positions count each U+FFFD as three bytes (#156).
- `StandardExtensions` lists the five names it left out, among them the `dot` and `puml` diagram fences (#157).

### Improvements

- The `carve.tableChart` extension with its standard renderer writes Chart.js data for a chart from a pipe table and keeps the table. `StandardExtensions` lists it (#158).
- `Lint` reports the separator row of a pasted Markdown table by default, as `markdown-table-separator-row` (#158).
- Word and Google Docs paste keeps page breaks in HTML import, and GFM import resolves links to repeated headings (#158).
- Large documents with many openers, nested references or table losses take linear time (#158).
- `LintOptions.Extensions` names the extensions a document is rendered with, so `Lint` no longer reports a link to an anchor that an extension writes, such as a glossary, as broken (#157).
- `EngineError` has `Option`, `Path`, `Reason` and `Diagnostics`, which show the refused option or tree field and the losses of a refused render or write (#154).
- The reference documents BBCode import through `ImportDocument` (#157).

**Full Changelog**: https://github.com/markup-carve/carve-go/compare/v0.2.3...v0.2.4

## [0.2.3] - 2026-12-19

Built on carve 0.2.3 (#150). The embedded WASI engine comes from carve-rs
0.2.3 at `cc013410aacf2cefd53bc5f9391e929023a12d4e`.

### Fixes

- The refreshed engine brings carve-rs 0.2.3 fixes to the parser, writer, formatter, lint, HTML import and diagnostic ranges (#150).

### Improvements

- Style lint checks are opt-in. `Lint` leaves them out unless `LintOptions.Rules` turns them on, and six checks report fewer false positives (#150).
- Code and div fence openers accept attributes and merge them with the attributes above the fence (#150).
- HTML round trips keep frontmatter formats, attributes and values (#150).

**Full Changelog**: https://github.com/markup-carve/carve-go/compare/v0.2.2...v0.2.3

## [0.2.2] - 2026-12-15

Built on carve 0.2.2 (#149). The embedded WASI engine comes from carve-rs
0.2.2 at `bbc672d08c4bdf93238fbaab82ea639cd80b7ec8`.

### Fixes

- Markdown export keeps the asterisks around nested emphasis or strong text at the beginning or end of an enclosing mark (#149).

### Improvements

- Pass `alignmentClasses` to `ImportDocumentWithOptions` to map HTML alignment to CSS classes of your choice (#149).

**Full Changelog**: https://github.com/markup-carve/carve-go/compare/v0.2.1...v0.2.2

## [0.2.1] - 2026-12-12

Built on carve 0.2.1. The embedded WASI engine is built from the published
carve-rs 0.2.1 release (`f231ead0fa9a3c6ee172250cac61075f9f2245b5`). The Go API continues to use the engine's JSON call boundary.

### Breaking

- The AST follows version 3.0, including core node IDs. The engine now renders
  `<=>` as text; use `<==>` for `⇔`. Its tree can contain six new long-arrow
  smart punctuation kinds.

### Fixes

- Reject HTML render options when writing an included document to a non-HTML
  target (#142).
- The refreshed engine includes fixes to parser, renderer, writer, import and
  lint behavior since carve-rs 0.2.0.

### Improvements

- Remove the unsupported `WriteOptions.Normalize` field (#144).

**Full Changelog**: https://github.com/markup-carve/carve-go/compare/v0.2.0...v0.2.1

## [0.2.0] - 2026-12-04

carve-go now binds Carve 0.2. The root package is the 0.2 binding; the 0.1 binding stays on the `0.1` branch and its `v0.1.x` tags. [docs/migration.md](docs/migration.md) maps each 0.1 call to its 0.2 counterpart, and the spec's `UPGRADING.md` lists what changes in rendered output.

### Breaking

- The root package `github.com/markup-carve/carve-go` is the Carve 0.2 binding. It calls the public `carve call` JSON boundary of the embedded carve-rs WASI engine (#114, #129). `DecisionTrace`, the stamp calls and the 0.1 render-loss report have no 0.2 counterpart.
- Raw HTML is escaped and the URL policy applies by default. `Options.RawHTML` allows trusted raw HTML, and `Options.Mode: "static"` replaces `Options.Static`.
- Tree JSON follows the 0.2 AST schema. Positions and diagnostic ranges are UTF-8 byte offsets.
- `Lint` takes `LintOptions{Rules, Platforms, Include}` with the 0.2 rule catalog.
- `FromHTML`, `FromMarkdown` and `ImportDocument` return the 0.2 `importDocument` record (`tree`, `source`, `diagnostics`), not Carve source with a fidelity report (#126).
- A diagnostic from an included file carries `File` and a byte `Range`, but no include chain.

### Improvements

- `Options.Extensions` and `Options.Renderers` select the engine's standard extensions, the navigation extensions included. `StandardExtensions` lists them (#117, #119, #120).
- `RenderWithIncludes` and `Lint` with an `Include` expand includes inside the mounted root (#117).
- `Parse`, `RenderWithDiagnostics`, `RenderTree`, `WriteTree`, `EncodeTree`, `DecodeTree`, `ValidateTree`, `IncludeDependencies` and `Call` expose the 0.2 tree and tooling calls (#114).
- `ToMarkdown`, `ToPlainText`, `ToANSI`, `ToCarve` and `Format` write through the engine's writers (#122, #123).
- `Options.HeadingShift` adds 0 to 5 to every heading level (#125).
- `SelectIncludeRegion` returns the line range of a named include region (#136).
- `ImportDocumentWithOptions` passes import options to the engine, such as the HTML node budget `maxNodes` (#137).
- Image fences keep a safe `xmlns:xlink` in an inlined SVG (#135).
- The embedded engine is the published carve-rs 0.2.0 release, commit `74f3af6b1b4a228555e52029e556a1579d557c59` in `internal/wasm/REV` (#121, #122).

**Full Changelog**: https://github.com/markup-carve/carve-go/compare/v0.1.11...v0.2.0


## [0.1.11] - 2026-11-12

Rendering, import and lint follow the published carve-rs 0.1.14 engine and the carve 0.1.14 spec.

### Breaking

- `FromHTML` no longer reads `data-djot-*` roundtrip carriers, `data-djot-src` included; only `data-carve-*` is read (markup-carve/carve#5735).
- Lint suppression directives accept only `heading-level-skip`; `a11y/heading-jump` is no longer an alias for it (markup-carve/carve#5735).
- Lint reports a refused own-line `+` after a block as `refused-continuation-marker`; a refused first-block `+` keeps `continuation-marker-refused` (markup-carve/carve-rs#4201).
- `ToMarkdown` returns an error when a roundtrip carrier has no Markdown spelling, instead of failing inside the engine (markup-carve/carve-rs#4252).

### Fixes

- Block ownership, `+` attachment, comment spans, lazy lines, tables, captions, includes and inline pairing follow the 0.1.14 spec rulings (#109, #110, #112).
- `FromMarkdown` drops a destination whose scheme the renderer denies and reports where, and keeps footnote-used definitions (#112).

### Improvements

- The embedded engine is carve-rs 0.1.14: braced table cell alignment (`|={>}`), `***` and native `|=` headers in `ToCarve`, and first-line `---` frontmatter that runs to the end of the document without a closer (#109, #110, #112).

**Full Changelog**: https://github.com/markup-carve/carve-go/compare/v0.1.10...v0.1.11

## [0.1.10] - 2026-10-25

Task lists carry progress and blocked states through the Go binding. Rendering and import follow the 0.1.13 engine fixes.

### Fixes

- List items stay open after line comments. Empty link destinations keep literal tabs, and Markdown destinations keep escaped parentheses (#105).
- HTML import preserves header rowspans and empty header alignment. Markdown export reports a dropped title on a fence without a language (#105).

### Improvements

- Progress `[/]` and blocked `[!]` tasks render and round trip; `[_]` is accepted as an open task alias (#105).

**Full Changelog**: https://github.com/markup-carve/carve-go/compare/v0.1.9...v0.1.10

## [0.1.9] - 2026-10-24

### Improvements

- Update to the published carve-rs 0.1.12 engine. Table spans, wrapped attributes, and continuation markers follow the latest spec rules. Markdown output reports four new loss codes: `markdown-container-flattened`, `markdown-caption-flattened`, `markdown-attributes-dropped`, and `raw-html-escaped` (#102).

## [0.1.8] - 2026-10-23

### Breaking

- `Options.Safe` now leaves include directives literal in `RenderWithIncludes`, so untrusted input reads no files (#101, markup-carve/carve-rs#2911).
- `LintFinding` gained an `IncludedBy` slice, so it can no longer be compared with `==` (#101).

### Improvements

- Update to carve-rs 0.1.11, with its fixes to quote `+` followers, fences in nested containers, description separators and Markdown import (#101).
- `Options.AlignTables` and `ToCarveOptions` write tables with padded columns (#101, markup-carve/carve#3333).
- `SelectIncludeRegion` finds the lines of an `@region:name`, with the marker rules of a Carve or a `@code` include (#101).
- `LintOptions.Include` lints included files too; their findings carry `File` and the `IncludedBy` chain (#101).
- `IncludeWarning.Rule` documents every include rule id, including `include-non-text` (#101).

## [0.1.7] - 2026-10-18

### Breaking

- AST roots now carry `astVersion: "1.2"`; empty destinations now parse as links and images (#99).

### Fixes

- Angle autolinks survive Markdown conversion and round trips (#98).

### Improvements

- Update to carve-rs 0.1.10 for CSV and TSV table fences and list continuation indentation in plain text (#99).

## [0.1.6] - 2026-10-14

### Breaking

- The embedded engine is carve-rs 0.1.9, so the AST follows contract 1.1: a cell joined across lines holds a `cell_wrap` node between its text halves, tables carry `separatorWidths`, and `delim` and `bulletChar` appear only for `)` and `*` (#96, markup-carve/carve-rs#2482).
- New loss codes such as `carrier-attribute-dropped`, `list-style-dropped` and `frontmatter-synthesized`. A check that fails on unknown codes has to list them (#96, markup-carve/carve-rs#2523).
- Image alt text and quoted include paths decode punctuation escapes, so double a literal backslash. The include rename warning's rule id is now `include-id-rename` instead of `include-heading-id-rename` (#92, markup-carve/carve#2772).

### Fixes

- A Markdown import keeps an empty diagnostic list when the engine supplied a report, and uses the fallback warning only when the report is absent (#92).
- Adjacent alphabetic and Roman ordered lists stay separate through HTML import and formatting (#94).
- Under the article profile, denied raw blocks become code blocks that keep their payload (#94).

### Improvements

- Markdown import reports assess construct fidelity, including preserved constructs as well as losses (#94).
- Ordered lists keep a `)` delimiter as `data-delim` in HTML and through Markdown import (#94).

## [0.1.5] - 2026-10-07

### Changed

- The embedded engine moves from carve-rs 0.1.6 to 0.1.8, two releases and 396
  commits of engine work. Rendering changes: measured against the spec commit
  0.1.8 pins, the previous artifact rendered 204 of 2225 mandatory corpus
  documents differently from the spec and the rebuilt one renders 0. Most of the
  movement is container and column reading (fence and colon closers measured
  from their authored base, comments and definitions folding under a term,
  flush-left lines below a nested item), plus exact-case name lookup for
  cross-references, glossary terms and include selectors, and table row-group
  metadata.

### Added

- `Lint`, `LintContext`, `LintWithOptions` and `LintWithOptionsContext` run the
  engine's lint pass and return `[]LintFinding` with the path, 1-based position,
  rule id and message. Findings are not an error: the engine signals them with
  exit 1 and this package returns them with a nil error, reserving an error for
  exit 2, which is an unreadable input or an option the engine did not
  understand. A clean document returns an empty, non-nil slice. `LintOptions`
  selects extensions for the pass; the bundle changes which rules report, not
  only how many. The engine has carried `carve lint` since before the previously
  pinned revision, so every lint rule in the embedded artifact was unobservable
  from Go until now, and `docs/reference.md` said the subcommand did not exist
  (#80).
- `RenderChecked` and `RenderCheckedContext` return the engine's render-loss
  report beside the output, over `--report-losses`. `CheckedOptions` embeds
  `Options` and adds `Strict` (`--strict-losses`), `AllowLoss`
  (`--allow-loss`) and `MaxLosses` (`--max-render-losses`); its zero value
  reports without refusing anything, so a non-strict checked render returns
  what `Render` returns plus the report. `MaxLosses` bounds `RenderReport.Losses`
  and never `RenderReport.TotalLosses`, and is a pointer because the engine
  accepts 0 for totals with no detail. A strict refusal is a `*RenderLossError`
  carrying the report. `RenderReport.Raw` keeps the engine's JSON verbatim, and
  a test fails if the engine emits a field the typed struct does not model
  (#81).
- `FromHTMLOptions` and `FromHTMLOptionsContext` take an `ImportOptions` whose
  `Mode` selects the engine's HTML import mode. The argument list hard-coded
  `--mode safe`, so `ImportSemantic` was unreachable and `MigrationReport.Mode`
  could only ever read back `safe`. The zero value stays safe, so existing
  callers do not move, and an unaccepted mode surfaces the engine's own usage
  error instead of a list duplicated here (#82).
- `internal/wasm/ENGINE_VERSION` records the version the embedded artifact
  reports for itself, and `TestTheEmbeddedEngineReportsTheRecordedVersion`
  holds the bytes to it. The engine gained `carve --version` in carve-rs 0.1.8,
  which is the first thing carried inside the binary that names which engine it
  is; `internal/wasm/REV` is text beside the artifact and the digest proves only
  that the bytes are intact.

### Fixed

- A line holding a single `|` followed by an attribute block, such as `|{.x}`,
  renders as paragraph text. Every artifact up to v0.1.4 aborted the guest
  module on those five bytes: the line reached the table check, which panicked
  rather than reading it as ordinary paragraph text, and the trap reached a
  caller as `wasm error: unreachable` with no way to tell an invalid document
  from a dead engine (markup-carve/carve-rs#2341, #83).
- `Options.Extensions` now selects extensions by registry key, one
  `--extension KEY` per element, instead of sending the whole bundle for any
  non-empty slice. A caller listing `math-block` no longer also gets spoiler,
  details and the other 29; an empty slice selects none, `Static` with no
  selection still sends the bundle, and an unknown key is an error naming the
  keys the registry holds (#78).
- `FromMarkdown` returns the engine's own import report instead of a fixed
  placeholder claiming none was produced. It now passes `--report -` the way
  `FromHTML` already did, so a caller sees the real diagnostics: importing
  `1. [ ] ordered task` reports the dropped checkbox, and a plain-text document
  reports `literal-text-verified`/preserved rather than a conservative
  `dropped`. The synthesized `fidelity-unverified` row remains only for the
  case where the engine genuinely returns no report. `MigrationResult` and
  `MigrationReport` are unchanged (#79).

## [0.1.4] - 2026-10-02

### Fixed

- The embedded `internal/wasm/carve.wasm` no longer carries the build host's
  filesystem paths. Up to 0.1.3 it held 96 strings naming one developer's home
  directory and cargo registry, because Rust records the source path of every
  file a panic can fire in and a release build keeps them, so every install
  carried that layout inside the WebAssembly it imports (#70). The artifact was
  rebuilt under `--remap-path-prefix`, from the carve-rs revision
  `internal/wasm/REV` already named, so the engine did not move: those 96
  strings read `/cargo/registry`, and the 1740 mandatory corpus documents still
  render byte-identically. `TestNoHostPathsInTrackedBinaries` scans tracked
  binaries whole, which is the arm a line-based guard could not have, and fails
  the suite on the next one.

- `build-wasm.sh` resolves its carve-rs checkout from the script's own location
  instead of an absolute path that existed on one machine (#69). The script as
  shipped now runs wherever a carve-rs checkout sits beside this one, so a
  reader can rebuild the committed artifact and compare it against its source;
  when neither that sibling nor `CARVE_RS` resolves, the error names both
  locations it tried and carries the clone recipe.

## [0.1.3] - 2026-09-19

### Added

- `RenderWithIncludes` expands `{{ path }}` directives against a caller-supplied
  containment root, returning the rendered output, the per-directive warnings and
  the dependency list a host watches for rebuilds (markup-carve/carve-go#64).
  Every other entry point still leaves directives literal.

### Changed

- Engine rebuilt from carve-rs `2e9c43f2` to released 0.1.6 (`d7837249`). The
  first half of that range is where the include pass lives, and it changed 41 of
  1695 corpus documents, all of them from wrong to right. The second half brings
  the 0.1.6 writer and parser fixes: the Markdown and Carve writers escape what
  would reopen a construct on the way back in, and parsing tightens around
  braced inlines, forced closers, escaped markers, adjacent links, blank table
  rows and a code span's closer. The artifact is byte-identical on the whole
  corpus at the spec it pins, 1740 of 1740 documents.

- **Breaking:** A substitution node in the tree carries `old` and `new` as
  arrays of inline nodes, where it carried the strings `oldText` and `newText`.
  A caller reading that node walks the halves instead of reading them
  (markup-carve/carve-rs#1756).

- **Breaking:** Migration reports use schema version 2 and classify importer outcomes as
  preserved, normalized, degraded, or dropped with explicit confidence. Opaque
  `raw-preserved` HTML is degraded, truncated reports and unknown future codes
  fail closed as dropped/fallback, and the stale `structure-split` code is gone.
- Markdown reports explicitly mark construct-level fidelity as unverified
  on every import, using dropped/fallback as a conservative worst-case gate,
  until the embedded engine exposes native Markdown diagnostics. This replaces
  the previous empty diagnostics array.

## [0.1.2] - 2026-08-27

### Fixed

- An over-cap document under a `Profile` is an **error**, not an empty render
  reported as success (#56, markup-carve/carve-rs#1194). `Profile: "comment"`
  above 100,000 bytes and `Profile: "minimal"` above 10,000 returned `("", nil)`;
  they now return the engine's `max_length_exceeded` line, naming the limit and
  the size given. The refusal reaches every render target, `--carve` included
  (markup-carve/carve-rs#1198).

### Changed

- Rebuild the embedded engine from carve-rs `a33c42a` onto released carve-rs
  0.1.4 (`2e9c43f2`), 250 commits. Beyond the refusal
  above, the rendering changes an existing document can see are carve-rs' own
  `Unreleased` section - among them: `=>` is no longer an arrow and `<==` is the
  canonical left double arrow, a hyphen run opening a word is a flag rather than
  a dash, a table cell's marker run must be followed by a space, `<thead>` and
  `<tfoot>` write one row per line, and diagrams, tab sets, code groups and the
  footnote/index back-links carry accessible names (PART 9 §16a). The final
  release rebuild also includes typed citation items, published block-image
  promotion, the `{empty}` spelling for an empty definition body, and the
  definition/footnote/list continuation-column fixes from carve-rs 0.1.4.
- The embedded artifact renders all 1538 mandatory documents at the spec
  commit carve-rs 0.1.4 pins byte-identically, including the AST vocabulary and
  schema-field checks.

### Added

- `FromHTML` and `FromMarkdown`, with context variants, expose canonical
  migration and a shared machine-readable loss report.
- **Markdown, plain-text, ANSI and canonical-Carve output** - `ToMarkdown`,
  `ToPlainText`, `ToANSI`, `ToCarve`, each with a `Context` variant, plus
  `Render`/`RenderContext` and the `OutputFormat` type for a non-HTML format
  with options. The embedded engine already understood every one of these
  flags, so this needs no rebuild and no new dependency; `OutputHTML` is the
  zero value, so existing callers are unaffected. `ToCarve` is the formatter:
  it returns what `carve fmt` writes, and it is idempotent.

  `Options.Static` is rejected for non-HTML formats rather than ignored.
  `Options.Symbols` reaches HTML only - an engine limitation, pinned by a test
  and documented in the README.

- `Options.Symbols` renders `:name:` shortcodes, mapping each entry to the
  engine's repeatable `--symbol NAME=VALUE` (#52, #53). Keys are sorted, because
  Go randomizes map iteration and an unsorted range built a different command
  line on every call for the same map. An empty name, a name containing `=` and
  a NUL in either half are refused rather than corrupted; anything the engine's
  shortcode grammar cannot match is inert, not an error. Values are substituted
  raw, so the map is trusted configuration and must never be built from user
  input.

## [0.1.1] - 2026-08-18

### Security

- A list-valued URL attribute is probed at every candidate, not at its head
  (PART 9 §25, markup-carve/carve#1320). The sanitizer read only the leading
  scheme of the value, so `srcset="safe.png 1x, javascript:alert(1) 2x"` passed
  on its second entry; `srcset`, `imagesrcset`, `ping` and `attributionsrc` are now
  split and every candidate is read. The engine embedded in `v0.1.0` predates
  the fix, so the module published so far carries the defect.

### Changed

- Rebuild the embedded engine from carve-rs `1d788a73` onto carve-rs `0.1.3`
  (`a33c42ade077467733435322a66cce7957cd491c`), 163 commits. The rendering
  changes an existing document can see are carve-rs' own `0.1.3` changelog
  section.
- The spec corpus this artifact renders byte-identically is 1259 documents.

## [0.1.0] - 2026-08-10

First release. `ToHTML` and the AST surface over a carve-rs engine embedded as
WebAssembly and driven with wazero, so the module has no cgo and no external
process.

[Unreleased]: https://github.com/markup-carve/carve-go/compare/v0.2.4...HEAD
[0.2.4]: https://github.com/markup-carve/carve-go/compare/v0.2.3...v0.2.4
[0.2.3]: https://github.com/markup-carve/carve-go/compare/v0.2.2...v0.2.3
[0.2.2]: https://github.com/markup-carve/carve-go/compare/v0.2.1...v0.2.2
[0.2.1]: https://github.com/markup-carve/carve-go/compare/v0.2.0...v0.2.1
[0.2.0]: https://github.com/markup-carve/carve-go/compare/v0.1.11...v0.2.0
[0.1.11]: https://github.com/markup-carve/carve-go/compare/v0.1.10...v0.1.11
[0.1.10]: https://github.com/markup-carve/carve-go/compare/v0.1.9...v0.1.10
[0.1.9]: https://github.com/markup-carve/carve-go/compare/v0.1.8...v0.1.9
[0.1.8]: https://github.com/markup-carve/carve-go/compare/v0.1.7...v0.1.8
[0.1.7]: https://github.com/markup-carve/carve-go/compare/v0.1.6...v0.1.7
[0.1.6]: https://github.com/markup-carve/carve-go/compare/v0.1.5...v0.1.6
[0.1.5]: https://github.com/markup-carve/carve-go/compare/v0.1.4...v0.1.5
[0.1.4]: https://github.com/markup-carve/carve-go/compare/v0.1.3...v0.1.4
[0.1.3]: https://github.com/markup-carve/carve-go/compare/v0.1.2...v0.1.3
[0.1.2]: https://github.com/markup-carve/carve-go/compare/v0.1.1...v0.1.2
[0.1.1]: https://github.com/markup-carve/carve-go/compare/v0.1.0...v0.1.1
[0.1.0]: https://github.com/markup-carve/carve-go/releases/tag/v0.1.0
