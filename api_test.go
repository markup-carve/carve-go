package carve

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
)

func TestRenderAndPolicy(t *testing.T) {
	html, err := ToHTML("Hi *there*")
	if err != nil {
		t.Fatal(err)
	}
	if html != "<p>Hi <strong>there</strong></p>" {
		t.Fatalf("HTML = %q", html)
	}
	safe, err := ToHTML("```=html\n<b>raw</b>\n```")
	if err != nil {
		t.Fatal(err)
	}
	raw, err := ToHTMLOptions("```=html\n<b>raw</b>\n```", Options{RawHTML: true})
	if err != nil {
		t.Fatal(err)
	}
	if safe == raw || !strings.Contains(raw, "<b>raw</b>") {
		t.Fatalf("rawHtml default/opt-in: %q / %q", safe, raw)
	}
	_, err = ToHTMLOptions("[x](javascript:alert(1))", Options{URLPolicy: &URLPolicy{Deny: []string{"javascript"}}})
	if err != nil {
		t.Fatal(err)
	}
}

func TestEmbeddedEngine021Arrows(t *testing.T) {
	for _, tc := range []struct {
		source string
		want   string
	}{
		{"<=>", "<p>&lt;=&gt;</p>"},
		{"<==>", "<p>⇔</p>"},
		{"---> <--- <---> ===> <=== <===>", "<p>⟶ ⟵ ⟷ ⟹ ⟸ ⟺</p>"},
	} {
		got, err := ToHTML(tc.source)
		if err != nil || got != tc.want {
			t.Errorf("ToHTML(%q) = %q, %v; want %q", tc.source, got, err, tc.want)
		}
	}
}

func TestRenderWithIncludesRejectsNonHTMLRenderOptions(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "part.crv"), []byte("Included"), 0600); err != nil {
		t.Fatal(err)
	}
	inc := Include{Root: root, SourcePath: filepath.Join(root, "main.crv")}
	for _, opts := range []Options{{Mode: "static"}, {Profile: "comment"}, {RawHTML: true}} {
		_, err := RenderWithIncludes("{{ part.crv }}", OutputMarkdown, opts, inc)
		if err == nil || !strings.Contains(err.Error(), "writer does not read render options") {
			t.Fatalf("options %+v: %v", opts, err)
		}
	}
	if _, err := RenderWithIncludes("{{ part.crv }}", OutputMarkdown, Options{}, inc); err != nil {
		t.Fatal(err)
	}
}

func TestConcurrentCalls(t *testing.T) {
	var group sync.WaitGroup
	for i := 0; i < 12; i++ {
		group.Add(1)
		go func() {
			defer group.Done()
			html, err := ToHTML("Hi *there*")
			if err != nil || html != "<p>Hi <strong>there</strong></p>" {
				t.Errorf("concurrent render: %q (%v)", html, err)
			}
		}()
	}
	group.Wait()
}

func TestParseAndDiagnostics(t *testing.T) {
	parsed, err := Parse(context.Background(), "# Title", Options{})
	if err != nil {
		t.Fatal(err)
	}
	if !json.Valid(parsed.Tree) {
		t.Fatalf("invalid tree: %s", parsed.Tree)
	}
	var root struct {
		Type string `json:"type"`
	}
	if err := json.Unmarshal(parsed.Tree, &root); err != nil || root.Type == "" {
		t.Fatalf("tree root: %s (%v)", parsed.Tree, err)
	}
	if _, err := Parse(context.Background(), "Hi", Options{RawHTML: true}); err == nil {
		t.Fatal("parse accepted an option it does not read")
	}
	withRecord, err := RenderWithDiagnostics(context.Background(), "Hi", Options{})
	if err != nil || withRecord.HTML != "<p>Hi</p>" {
		t.Fatalf("render record: %+v (%v)", withRecord, err)
	}
	fromTree, err := RenderTree(context.Background(), parsed.Tree, Options{})
	if err != nil || !strings.Contains(fromTree.HTML, "Title") {
		t.Fatalf("render tree: %+v (%v)", fromTree, err)
	}
	encoded, err := EncodeTree(context.Background(), parsed.Tree)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := DecodeTree(context.Background(), encoded)
	if err != nil || !json.Valid(decoded) {
		t.Fatalf("decode tree: %s (%v)", decoded, err)
	}
	if err := ValidateTree(context.Background(), decoded); err != nil {
		t.Fatal(err)
	}
}

func TestWriterRegistryHTMLAndRawCall(t *testing.T) {
	written, err := Write(context.Background(), "Hi *there*", "html", Options{})
	if err != nil || written != "<p>Hi <strong>there</strong></p>" {
		t.Fatalf("HTML writer: %q (%v)", written, err)
	}
	var result struct {
		HTML string `json:"html"`
	}
	err = Call(context.Background(), map[string]any{"call": "render", "source": "Hi"}, &result)
	if err != nil || result.HTML != "<p>Hi</p>" {
		t.Fatalf("raw call: %+v (%v)", result, err)
	}
	tree, err := ParseAST("Hi")
	if err != nil {
		t.Fatal(err)
	}
	writtenTree, err := WriteTree(context.Background(), tree, "html", WriteOptions{})
	if err != nil || writtenTree.Output != "<p>Hi</p>" {
		t.Fatalf("write tree: %+v (%v)", writtenTree, err)
	}
	heading, err := Write(context.Background(), "# Title", "html", Options{HeadingIDs: "off"})
	if err != nil || strings.Contains(heading, "id=") {
		t.Fatalf("write ignored heading IDs option: %q (%v)", heading, err)
	}
	raw, err := Write(context.Background(), "```=html\n<b>raw</b>\n```", "html", Options{RawHTML: true})
	if err != nil || raw != "<b>raw</b>" {
		t.Fatalf("write ignored raw HTML option: %q (%v)", raw, err)
	}
}

func TestLintAndValidation(t *testing.T) {
	entries, err := Lint(context.Background(), "# Title", LintOptions{})
	if err != nil || entries == nil {
		t.Fatalf("lint: %#v (%v)", entries, err)
	}
	_, err = Lint(context.Background(), "Hi", LintOptions{Rules: map[string]string{"not-a-rule": "on"}})
	var engineErr *EngineError
	if !errors.As(err, &engineErr) || engineErr.Category != "usage" {
		t.Fatalf("rule error: %v", err)
	}
	_, err = ToHTMLOptions("Hi", Options{Extensions: []string{"spoiler"}})
	if !errors.As(err, &engineErr) || engineErr.Name != "CarveOptionError" {
		t.Fatalf("unknown extension: %v", err)
	}
}

func TestEngineErrorDetails(t *testing.T) {
	var engineErr *EngineError
	_, err := Format(context.Background(), "= \r", false)
	if !errors.As(err, &engineErr) || len(engineErr.Diagnostics) != 1 {
		t.Fatalf("write error: %+v (%v)", engineErr, err)
	}
	loss := engineErr.Diagnostics[0]
	if loss.Code != "structure-unspellable" || loss.Path != "/children/0" || loss.Range == nil || *loss.Range != (Range{0, 3}) {
		t.Errorf("write loss: %+v", loss)
	}
	_, err = ToHTMLOptions("Hi", Options{Extensions: []string{"carve.nope"}})
	if !errors.As(err, &engineErr) {
		t.Fatalf("option error: %v", err)
	}
	if engineErr.Option != "extensions" || engineErr.Path != "/extensions" || engineErr.Reason != "invalid-value" {
		t.Errorf("option error: %+v", engineErr)
	}
}

func TestStandardExtensions(t *testing.T) {
	html, err := ToHTMLOptions(":wiki[Page]", Options{Extensions: []string{"carve.wiki"}})
	if err != nil || html != "<p>Page</p>" {
		t.Fatalf("carve.wiki: %q (%v)", html, err)
	}
	source := "::: tabs\n::: tab {title=A}\nx\n:::\n:::\n"
	html, err = ToHTMLOptions(source, Options{Extensions: []string{"carve.tabs"}, Renderers: map[string]string{"carve.tabs": "standard"}})
	if err != nil || !strings.Contains(html, `class="tabs"`) {
		t.Fatalf("carve.tabs: %q (%v)", html, err)
	}
	_, err = ToHTMLOptions(source, Options{Extensions: []string{"carve.tabs"}, Renderers: map[string]string{"carve.tabs": "host"}})
	var engineErr *EngineError
	if !errors.As(err, &engineErr) || !strings.Contains(engineErr.Message, "standard") {
		t.Fatalf("host renderer: %v", err)
	}
	for _, name := range StandardExtensions {
		if _, err := ToHTMLOptions("Hi", Options{Extensions: []string{name}}); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
	}
	html, err = ToHTMLOptions("::: details\nBody\n:::\n", Options{Extensions: []string{"carve.details"}, Renderers: map[string]string{"carve.details": "standard"}})
	if err != nil || !strings.Contains(html, "<details>") {
		t.Fatalf("carve.details: %q (%v)", html, err)
	}
	if _, err := ToHTMLOptions("Hi", Options{Extensions: []string{"carve.nope"}}); err == nil {
		t.Fatal("an unknown extension name was accepted")
	}
}

func TestDiagramAliases(t *testing.T) {
	for name, source := range map[string]string{
		"carve.fencedRender.dot":  "``` dot\ndigraph{}\n```\n",
		"carve.fencedRender.puml": "``` puml\nA->B\n```\n",
	} {
		if !slices.Contains(StandardExtensions, name) {
			t.Errorf("%s absent from StandardExtensions", name)
		}
		html, err := ToHTMLOptions(source, Options{Extensions: []string{name}, Renderers: map[string]string{name: "standard"}})
		if err != nil || strings.Contains(html, "<code") {
			t.Errorf("%s: %q (%v)", name, html, err)
		}
	}
}

func TestTableChart(t *testing.T) {
	const name = "carve.tableChart"
	if !slices.Contains(StandardExtensions, name) {
		t.Errorf("%s absent from StandardExtensions", name)
	}
	html, err := ToHTMLOptions("{chart=bar}\n|= A |= B |\n| x | 1 |\n", Options{Extensions: []string{name}, Renderers: map[string]string{name: "standard"}})
	if err != nil || !strings.Contains(html, `class="chart-figure"`) || !strings.Contains(html, "<table") {
		t.Errorf("%s: %q (%v)", name, html, err)
	}
}

// A glossary writes the anchor, so only a lint that knows the extension finds it.
func TestLintReadsExtensions(t *testing.T) {
	const source = "[x](#gls)\n\n::: glossary\n: a\n\n  b\n:::\n"
	root := t.TempDir()
	inc := &Include{Root: root, SourcePath: filepath.Join(root, "main.crv")}
	for _, include := range []*Include{nil, inc} {
		entries, err := Lint(context.Background(), source, LintOptions{Include: include})
		if err != nil || len(entries) != 1 || entries[0].Code != "broken-fragment-link" {
			t.Errorf("without extensions: %+v (%v)", entries, err)
		}
		entries, err = Lint(context.Background(), source, LintOptions{Include: include, Extensions: []string{"carve.glossary"}})
		if err != nil || len(entries) != 0 {
			t.Errorf("with carve.glossary: %+v (%v)", entries, err)
		}
	}
}

func TestNavigationExtensions(t *testing.T) {
	names := []string{"carve.autolink", "carve.externalLinks", "carve.headingNumbers", "carve.headingPermalinks", "carve.headingReference", "carve.linkPolicy", "carve.toc", "carve.tocPlacement"}
	for _, name := range names {
		found := false
		for _, listed := range StandardExtensions {
			if listed == name {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("%s absent from StandardExtensions", name)
		}
		html, err := ToHTMLOptions("Hi", Options{Extensions: []string{name}})
		if err != nil || html != "<p>Hi</p>" {
			t.Fatalf("%s: %q (%v)", name, html, err)
		}
	}
}

func TestHeadingShift(t *testing.T) {
	// carve#6325 (C2-H-208): headingShift replaced the carve.headingLevelShift extension.
	for _, listed := range StandardExtensions {
		if listed == "carve.headingLevelShift" {
			t.Fatal("carve.headingLevelShift is still listed")
		}
	}
	html, err := ToHTMLOptions("= H\n", Options{HeadingShift: 1})
	var engineErr *EngineError
	if errors.As(err, &engineErr) && strings.Contains(engineErr.Message, "unknown option") {
		t.Skip("the embedded engine predates headingShift")
	}
	if err != nil || !strings.Contains(html, "<h2") {
		t.Fatalf("shift 1: %q (%v)", html, err)
	}
	result, err := RenderWithDiagnostics(context.Background(), "====== H\n", Options{HeadingShift: 1})
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, entry := range result.Diagnostics {
		found = found || entry.Code == "heading-shift-above-6"
	}
	if !found {
		t.Fatalf("an h6 shifted by 1 reported no heading-shift-above-6: %+v", result.Diagnostics)
	}
	if _, err := ToHTMLOptions("= H\n", Options{HeadingShift: 6}); err == nil {
		t.Fatal("headingShift 6 was accepted")
	}
}

func TestIncludesAndDependencies(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "part.crv"), []byte("*inside*"), 0600); err != nil {
		t.Fatal(err)
	}
	inc := Include{Root: root, SourcePath: filepath.Join(root, "main.crv")}
	result, err := RenderWithIncludes("{{ part.crv }}", OutputHTML, Options{}, inc)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(result.Output, "<strong>inside</strong>") {
		t.Fatalf("include HTML: %q", result.Output)
	}
	if len(result.Dependencies) != 1 || !result.Dependencies[0].Read || result.Dependencies[0].HostPath != filepath.Join(root, "part.crv") {
		t.Fatalf("dependencies: %#v", result.Dependencies)
	}
	missing, err := RenderWithIncludes("{{ missing.crv }}", OutputHTML, Options{}, inc)
	if err != nil {
		t.Fatal(err)
	}
	codes := []string{}
	for _, warning := range missing.Warnings {
		codes = append(codes, warning.Rule)
	}
	if !slices.Contains(codes, "include-not-found") {
		t.Fatalf("missing include warnings: %v", codes)
	}
	outside, err := RenderWithIncludes("{{ ../outside.crv }}", OutputHTML, Options{}, inc)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.ContainsFunc(outside.Diagnostics, func(d Diagnostic) bool { return d.Code == "include-outside-root" }) {
		t.Fatalf("outside include: %#v", outside.Diagnostics)
	}
}

func TestIncludeLint(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "part.crv"), []byte("Text\n"), 0600); err != nil {
		t.Fatal(err)
	}
	inc := Include{Root: root, SourcePath: filepath.Join(root, "main.crv")}
	entries, err := Lint(context.Background(), "{{ part.crv }}\n\n{{ missing.crv }}\n", LintOptions{Include: &inc})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.ContainsFunc(entries, func(d Diagnostic) bool { return d.Code == "include-not-found" }) {
		t.Fatalf("include lint: %#v", entries)
	}
}

func TestIncludeWithExtensions(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "part.crv"), []byte(":wiki[Page]"), 0600); err != nil {
		t.Fatal(err)
	}
	inc := Include{Root: root, SourcePath: filepath.Join(root, "main.crv")}
	result, err := RenderWithIncludes("{{ part.crv }}", OutputHTML, Options{Extensions: []string{"carve.wiki"}}, inc)
	if err != nil || result.Output != "<p>Page</p>" {
		t.Fatalf("include with extension: %q (%v)", result.Output, err)
	}
}

func TestUnresolvedIncludeLossNamesItsFile(t *testing.T) {
	root := t.TempDir()
	inc := Include{Root: root, SourcePath: filepath.Join(root, "main.crv")}
	result, err := RenderWithIncludes("{{ missing.crv }}", OutputHTML, Options{}, inc)
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range result.Diagnostics {
		if d.Code != "include-unresolved" {
			continue
		}
		if d.Message != `Include "missing.crv" could not be resolved.` {
			t.Fatalf("include-unresolved: %q", d.Message)
		}
	}
}

func TestIncludeDependenciesCall(t *testing.T) {
	tree, err := ParseAST("{{ part.crv }}")
	if err != nil {
		t.Fatal(err)
	}
	deps, err := IncludeDependencies(context.Background(), tree, "main.crv")
	if err != nil {
		t.Fatal(err)
	}
	if len(deps) != 1 || deps[0].Path != "part.crv" || deps[0].Read {
		t.Fatalf("literal include dependencies: %#v", deps)
	}
}

func TestIncludeMountConfinesSymlinks(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	secret := filepath.Join(outside, "secret.crv")
	if err := os.WriteFile(secret, []byte("secret"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(secret, filepath.Join(root, "link.crv")); err != nil {
		t.Skipf("symlink unavailable: %v", err)
	}
	opened, err := os.OpenRoot(root)
	if err != nil {
		t.Fatal(err)
	}
	defer opened.Close()
	file, err := (confinedFS{root: opened}).Open("link.crv")
	if err == nil {
		file.Close()
		t.Fatal("include mount read outside root")
	}
}

func TestWriters(t *testing.T) {
	source := "= Hi\n\n/em/ *strong*\n"
	if out, err := ToMarkdown(source); err != nil || out != "# Hi\n\n*em* **strong**\n" {
		t.Fatalf("Markdown writer: %q (%v)", out, err)
	}
	if out, err := ToPlainText(source); err != nil || out != "Hi\n\nem strong\n" {
		t.Fatalf("plain writer: %q (%v)", out, err)
	}
	if out, err := ToANSI(source); err != nil || !strings.Contains(out, "\x1b[3mem\x1b[0m") {
		t.Fatalf("ANSI writer: %q (%v)", out, err)
	}
	if out, err := FromMarkdown("Hi"); err != nil || !strings.Contains(string(out), `"source":"Hi\n"`) {
		t.Fatalf("Markdown importer: %s (%v)", out, err)
	}
	_, err := WriteTree(context.Background(), json.RawMessage(`{}`), "markdown", WriteOptions{})
	if err == nil || strings.Contains(err.Error(), "writer not available yet") {
		t.Fatalf("invalid tree was hidden as a missing writer: %v", err)
	}
}

// C2-W-035: the canonical writer writes a heading with `=`.
func TestCarveWriter(t *testing.T) {
	out, err := ToCarve("# Hi")
	if err != nil || out != "= Hi\n" {
		t.Fatalf("ToCarve: %q (%v)", out, err)
	}
	aligned, err := Format(context.Background(), "| a | longer |\n| b | c |\n", true)
	if err != nil || aligned != "| a | longer |\n| b | c      |\n" {
		t.Fatalf("Format aligned: %q (%v)", aligned, err)
	}
}

func TestHTMLImporter(t *testing.T) {
	raw, err := FromHTML("<p>Hello <strong>world</strong></p>")
	if err != nil {
		t.Fatal(err)
	}
	var imported struct {
		Source string `json:"source"`
		Tree   struct {
			Type string `json:"type"`
		} `json:"tree"`
	}
	if err := json.Unmarshal(raw, &imported); err != nil || imported.Source != "Hello *world*\n" || imported.Tree.Type != "document" {
		t.Fatalf("FromHTML: %s (%v)", raw, err)
	}
}

func TestHTMLImportTableWithWidthGap(t *testing.T) {
	raw, err := FromHTML(`<table id="t"><colgroup><col><col style="width:30%"></colgroup><tr><td>a</td><td>b</td></tr></table>`)
	if err != nil {
		t.Fatal(err)
	}
	var imported struct {
		Source      string `json:"source"`
		Diagnostics []struct {
			Code string `json:"code"`
		} `json:"diagnostics"`
	}
	if err := json.Unmarshal(raw, &imported); err != nil {
		t.Fatal(err)
	}
	if imported.Source != "{#t}\n| a | b |\n" {
		t.Errorf("source: %q", imported.Source)
	}
	if len(imported.Diagnostics) != 1 || imported.Diagnostics[0].Code != "field-unspellable" {
		t.Errorf("diagnostics: %s", raw)
	}
}

func TestPinnedArtifact(t *testing.T) {
	rev, err := os.ReadFile("internal/wasm/REV")
	if err != nil || len(strings.TrimSpace(string(rev))) != 40 {
		t.Fatalf("engine pin: %q (%v)", rev, err)
	}
	digest, err := os.ReadFile("internal/wasm/carve.wasm.sha256")
	if err != nil || !strings.HasSuffix(strings.TrimSpace(string(digest)), "carve.wasm") {
		t.Fatalf("engine digest: %q (%v)", digest, err)
	}
}

// C2-T-003: the engine importers stay reachable; FromMarkdown reads GFM.
func TestMarkdownImport(t *testing.T) {
	source := "| a |\n|---|\n| b |\n\n~~gone~~ *em*\n"
	got, err := FromMarkdown(source)
	if err != nil {
		t.Fatal(err)
	}
	want, err := ImportDocument(context.Background(), source, "gfm")
	if err != nil || string(got) != string(want) {
		t.Fatalf("FromMarkdown differs from gfm import: %s vs %s (%v)", got, want, err)
	}
	var record struct {
		Source string          `json:"source"`
		Tree   json.RawMessage `json:"tree"`
	}
	if err := json.Unmarshal(got, &record); err != nil || !strings.Contains(record.Source, "|=") || len(record.Tree) == 0 {
		t.Fatalf("GFM table did not import as a Carve table: %q (%v)", record.Source, err)
	}
	for _, format := range []string{"html", "markdown", "gfm", "djot", "bbcode"} {
		if _, err := ImportDocument(context.Background(), "*em*\n", format); err != nil {
			t.Fatalf("%s import: %v", format, err)
		}
	}
	if _, err := ImportDocument(context.Background(), "x", "rtf"); err == nil {
		t.Fatal("unknown import format accepted")
	}
}

func TestImportDocumentWithOptions(t *testing.T) {
	const html = "<p>a<!-- c -->b</p>"
	imported := func(options map[string]any) string {
		t.Helper()
		raw, err := ImportDocumentWithOptions(context.Background(), html, "html", options)
		if err != nil {
			t.Fatal(err)
		}
		var record struct {
			Source string `json:"source"`
		}
		if err := json.Unmarshal(raw, &record); err != nil {
			t.Fatal(err)
		}
		return record.Source
	}
	if got := imported(nil); got != "ab\n" {
		t.Fatalf("default import: %q", got)
	}
	if got := imported(map[string]any{"rawHtml": true}); got != "a`<!-- c -->`{=html}b\n" {
		t.Fatalf("rawHtml import: %q", got)
	}
	_, err := ImportDocumentWithOptions(context.Background(), html, "html", map[string]any{"unknown": true})
	var engineErr *EngineError
	if !errors.As(err, &engineErr) || engineErr.Name != "CarveOptionError" {
		t.Fatalf("unknown import option: %v", err)
	}
}

func TestWriteOptionsHaveOnlyWriterFields(t *testing.T) {
	typeOf := reflect.TypeOf(WriteOptions{})
	if _, present := typeOf.FieldByName("Normalize"); present {
		t.Fatal("Normalize belongs to formatting, not tree writing")
	}
	if typeOf.NumField() != 1 || typeOf.Field(0).Name != "AlignTables" {
		t.Fatalf("unexpected writer options: %v", typeOf)
	}
	formatted, err := Format(context.Background(), "# Heading\n", false)
	if err != nil || formatted != "= Heading\n" {
		t.Fatalf("format: %q (%v)", formatted, err)
	}
}

func TestStyleLintIsOptIn(t *testing.T) {
	source := "= a\n\n# b\n"
	mixed := func(entries []Diagnostic) bool {
		for _, entry := range entries {
			if entry.Code == "heading-marker-mixed" {
				return true
			}
		}
		return false
	}
	entries, err := Lint(context.Background(), source, LintOptions{})
	if err != nil || mixed(entries) {
		t.Fatalf("default lint reported a style rule: %+v (%v)", entries, err)
	}
	entries, err = Lint(context.Background(), source, LintOptions{Rules: map[string]string{"heading-marker-mixed": "on"}})
	if err != nil || !mixed(entries) {
		t.Fatalf("opted-in style rule missing: %+v (%v)", entries, err)
	}
}

func TestFenceOpenerAttributes(t *testing.T) {
	html, err := ToHTML("{.a}\n```go {.b #c}\nfmt\n```\n")
	if err != nil || html != `<pre id="c" class="a b"><code class="language-go">fmt`+"\n</code></pre>" {
		t.Fatalf("code fence: %q (%v)", html, err)
	}
	html, err = ToHTML("::: note {.b}\nx\n:::\n")
	if err != nil || !strings.Contains(html, `class="admonition note b"`) {
		t.Fatalf("div fence: %q (%v)", html, err)
	}
}

func TestStrictLossesRefuseTheRender(t *testing.T) {
	const source = "[x](javascript:a)"
	opts := Options{StrictLosses: true}
	for name, render := range map[string]func() (string, error){
		"ToHTMLOptions": func() (string, error) { return ToHTMLOptions(source, opts) },
		"Render":        func() (string, error) { return Render(source, OutputHTML, opts) },
		"Write":         func() (string, error) { return Write(context.Background(), source, "html", opts) },
	} {
		html, err := render()
		var engineErr *EngineError
		if html != "" || !errors.As(err, &engineErr) || engineErr.Name != "CarveRenderError" {
			t.Errorf("%s: %q (%v)", name, html, err)
		}
	}
	record, err := RenderWithDiagnostics(context.Background(), source, opts)
	if err != nil || record.HTML != "" || len(record.Diagnostics) != 1 || record.Diagnostics[0].Severity != "error" {
		t.Fatalf("render record: %+v (%v)", record, err)
	}
}

// C2-W-134: a heading that holds a carriage return has no Carve spelling.
func TestWriteRefusesUnspellableSource(t *testing.T) {
	out, err := Write(context.Background(), "= \r", "carve", Options{})
	var engineErr *EngineError
	if out != "" || !errors.As(err, &engineErr) || engineErr.Name != "CarveWriteError" {
		t.Fatalf("Write: %q (%v)", out, err)
	}
	tree, err := ParseAST("= \r")
	if err != nil {
		t.Fatal(err)
	}
	written, err := WriteTree(context.Background(), tree, "carve", WriteOptions{})
	if err != nil || len(written.Diagnostics) != 1 || written.Diagnostics[0].Code != "structure-unspellable" {
		t.Fatalf("WriteTree: %+v (%v)", written, err)
	}
}

func TestHeadingShiftInMarkdown(t *testing.T) {
	opts := Options{HeadingShift: 1}
	if out, err := Render("= Hello\n", OutputMarkdown, opts); err != nil || out != "## Hello\n" {
		t.Fatalf("Markdown: %q (%v)", out, err)
	}
	for _, format := range []OutputFormat{OutputPlainText, OutputANSI, OutputCarve} {
		if out, err := Render("= Hello\n", format, opts); err == nil {
			t.Errorf("%s accepted headingShift: %q", format, out)
		}
	}
	if _, err := Render("= Hello\n", OutputMarkdown, Options{HeadingShift: 1, RawHTML: true}); err == nil {
		t.Error("Markdown accepted rawHtml")
	}
}

func TestHeadingShiftWithIncludes(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "part.crv"), []byte("= Part\n"), 0600); err != nil {
		t.Fatal(err)
	}
	inc := Include{Root: root, SourcePath: filepath.Join(root, "main.crv")}
	for format, want := range map[OutputFormat][]string{
		OutputHTML:     {"<h2>Main</h2>", "<h2>Part</h2>"},
		OutputMarkdown: {"## Main\n", "## Part\n"},
	} {
		result, err := RenderWithIncludes("= Main\n\n{{ part.crv }}\n", format, Options{HeadingShift: 1}, inc)
		if err != nil {
			t.Errorf("%s: %v", format, err)
			continue
		}
		for _, heading := range want {
			if !strings.Contains(result.Output, heading) {
				t.Errorf("%s: %q lacks %q", format, result.Output, heading)
			}
		}
	}
	if _, err := RenderWithIncludes("= Main\n", OutputPlainText, Options{HeadingShift: 1}, inc); err == nil {
		t.Error("plain text accepted headingShift")
	}
}

func TestRenderCarveReadsItsOptions(t *testing.T) {
	out, err := Render("# Hello", OutputCarve, Options{Extensions: []string{"carve.tabs"}})
	if err != nil || out != "= Hello\n" {
		t.Fatalf("extensions: %q (%v)", out, err)
	}
	for _, opts := range []Options{{Extensions: []string{"carve.nope"}}, {RawHTML: true}, {Mode: "static"}} {
		out, err := Render("# Hello", OutputCarve, opts)
		var engineErr *EngineError
		if out != "" || !errors.As(err, &engineErr) || engineErr.Name != "CarveOptionError" {
			t.Errorf("options %+v: %q (%v)", opts, out, err)
		}
	}
}
