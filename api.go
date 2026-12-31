package carve

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

func unavailable(err error) bool {
	var engineErr *EngineError
	return errors.As(err, &engineErr) && engineErr.Category == "usage" &&
		strings.Contains(engineErr.Message, "not available in this engine yet")
}

// Options uses the 0.2 option names. The zero value keeps raw HTML disabled.
type Options struct {
	RawHTML    bool
	URLPolicy  *URLPolicy
	Mode       string
	Profile    string
	HeadingIDs string
	// HeadingShift adds 0 to 5 to every heading level (C2-H-208).
	HeadingShift int
	Symbols      map[string]string
	StrictLosses bool
	Roundtrip    bool
	SourceLines  bool
	// Extensions names standard extensions of the engine (C2-X-039), see
	// StandardExtensions. Host extensions take host code, which the WASI JSON
	// boundary has no form for (C2-T-010).
	Extensions []string
	// Renderers maps a standard extension to "standard", its standard renderer.
	Renderers map[string]string
}

// StandardExtensions lists the extensions Options.Extensions can name.
var StandardExtensions = []string{
	"carve.autolink",
	"carve.externalLinks",
	"carve.headingNumbers",
	"carve.headingPermalinks",
	"carve.headingReference",
	"carve.linkPolicy",
	"carve.toc",
	"carve.tocPlacement",
	"carve.cite", "carve.codeCallouts", "carve.codeGroup", "carve.colorSwatch", "carve.details",
	"carve.fencedRender.abc", "carve.fencedRender.chart", "carve.fencedRender.d2", "carve.fencedRender.dot", "carve.fencedRender.graphviz",
	"carve.fencedRender.mermaid", "carve.fencedRender.plantuml", "carve.fencedRender.puml", "carve.fencedRender.vega-lite", "carve.fencedRender.wavedrom",
	"carve.glossary", "carve.imgFence.image", "carve.imgFence.img", "carve.index", "carve.indexTerm", "carve.inlineFootnotesToParentheses",
	"carve.listTable", "carve.mathBlock", "carve.references", "carve.semanticSpan", "carve.smartQuotes",
	"carve.spoiler", "carve.spoilerBlock", "carve.tab", "carve.tableChart", "carve.tabNormalize", "carve.tabs", "carve.term", "carve.wiki",
}

type URLPolicy struct {
	Allow []string
	Deny  []string
}

// OutputFormat names a target in the 0.2 writer registry.
type OutputFormat string

const (
	OutputHTML      OutputFormat = "html"
	OutputMarkdown  OutputFormat = "markdown"
	OutputPlainText OutputFormat = "plain"
	OutputANSI      OutputFormat = "ansi"
	OutputCarve     OutputFormat = "carve"
)

func Render(source string, format OutputFormat, options Options) (string, error) {
	return RenderContext(context.Background(), source, format, options)
}

func RenderContext(ctx context.Context, source string, format OutputFormat, options Options) (string, error) {
	if format == "" || format == OutputHTML {
		return renderHTML(ctx, source, options)
	}
	if format == OutputCarve {
		opts, err := options.data()
		if err != nil {
			return "", err
		}
		return formatSource(ctx, source, opts)
	}
	return Write(ctx, source, string(format), options)
}

func (o Options) data() (map[string]any, error) {
	m := map[string]any{}
	if o.RawHTML {
		m["rawHtml"] = true
	}
	if o.URLPolicy != nil {
		if o.URLPolicy.Allow != nil && o.URLPolicy.Deny != nil {
			return nil, errors.New("carve: URLPolicy must select allow or deny")
		}
		if o.URLPolicy.Allow != nil {
			m["urlPolicy"] = map[string]any{"allow": o.URLPolicy.Allow}
		}
		if o.URLPolicy.Deny != nil {
			m["urlPolicy"] = map[string]any{"deny": o.URLPolicy.Deny}
		}
	}
	if o.Mode != "" {
		m["mode"] = o.Mode
	}
	if o.Profile != "" {
		m["profile"] = o.Profile
	}
	if o.HeadingIDs != "" {
		m["headingIds"] = o.HeadingIDs
	}
	if o.HeadingShift != 0 {
		m["headingShift"] = o.HeadingShift
	}
	if o.Symbols != nil {
		m["symbols"] = o.Symbols
	}
	if o.StrictLosses {
		m["strictLosses"] = true
	}
	if o.Roundtrip {
		m["roundtrip"] = true
	}
	if o.SourceLines {
		m["sourceLines"] = true
	}
	if len(o.Extensions) > 0 {
		m["extensions"] = o.Extensions
	}
	if len(o.Renderers) > 0 {
		m["renderers"] = o.Renderers
	}
	return m, nil
}

// Diagnostic is one 0.2 parse, render or lint record. Ranges use UTF-8 bytes.
type Diagnostic struct {
	Code     string `json:"code"`
	Severity string `json:"severity"`
	Channel  string `json:"channel"`
	Message  string `json:"message"`
	Path     string `json:"path,omitempty"`
	Range    *Range `json:"range,omitempty"`
	File     string `json:"file,omitempty"`
}
type Range struct {
	StartOffset int `json:"startOffset"`
	EndOffset   int `json:"endOffset"`
}
type RenderResult struct {
	HTML                  string       `json:"html"`
	Diagnostics           []Diagnostic `json:"diagnostics"`
	SuppressedDiagnostics int          `json:"suppressedDiagnostics"`
}
type ParseResult struct {
	Tree                  json.RawMessage `json:"tree"`
	Diagnostics           []Diagnostic    `json:"diagnostics"`
	SuppressedDiagnostics int             `json:"suppressedDiagnostics"`
}

type WriteOptions struct {
	AlignTables bool
}
type WriteResult struct {
	Output      string       `json:"output"`
	Diagnostics []Diagnostic `json:"diagnostics"`
}

// RenderTree writes HTML from a resolved 0.2 tree.
func RenderTree(ctx context.Context, tree json.RawMessage, options Options) (RenderResult, error) {
	opts, err := options.data()
	if err != nil {
		return RenderResult{}, err
	}
	var result RenderResult
	err = Call(ctx, map[string]any{"call": "renderWithDiagnostics", "tree": tree, "options": opts}, &result)
	return result, err
}

// WriteTree invokes a registered writer on a resolved 0.2 tree.
func WriteTree(ctx context.Context, tree json.RawMessage, target string, options WriteOptions) (WriteResult, error) {
	opts := map[string]any{}
	if options.AlignTables {
		opts["alignTables"] = true
	}
	var result WriteResult
	err := Call(ctx, map[string]any{"call": "writeWithDiagnostics", "tree": tree, "target": target, "options": opts}, &result)
	if err != nil && target != "html" && unavailable(err) {
		return WriteResult{}, fmt.Errorf("carve: %s writer not available yet: %w", target, err)
	}
	return result, err
}

func EncodeTree(ctx context.Context, tree json.RawMessage) (string, error) {
	var result struct {
		JSON string `json:"json"`
	}
	err := Call(ctx, map[string]any{"call": "encodeTree", "tree": tree}, &result)
	return result.JSON, err
}
func DecodeTree(ctx context.Context, encoded string) (json.RawMessage, error) {
	var result struct {
		Tree json.RawMessage `json:"tree"`
	}
	err := Call(ctx, map[string]any{"call": "decodeTree", "json": encoded}, &result)
	return result.Tree, err
}
func ValidateTree(ctx context.Context, tree json.RawMessage) error {
	return Call(ctx, map[string]any{"call": "validateTree", "tree": tree}, nil)
}

func renderHTML(ctx context.Context, source string, options Options) (string, error) {
	opts, err := options.data()
	if err != nil {
		return "", err
	}
	// renderWithDiagnostics reports a refused strictLosses render as a
	// diagnostic; only render turns it into an error.
	var result struct {
		HTML string `json:"html"`
	}
	err = Call(ctx, withSource(map[string]any{"call": "render", "options": opts}, source), &result)
	return result.HTML, err
}
func RenderWithDiagnostics(ctx context.Context, source string, options Options) (RenderResult, error) {
	opts, err := options.data()
	if err != nil {
		return RenderResult{}, err
	}
	var result RenderResult
	err = Call(ctx, withSource(map[string]any{"call": "renderWithDiagnostics", "options": opts}, source), &result)
	return result, err
}
func ToHTML(source string) (string, error) {
	return renderHTML(context.Background(), source, Options{})
}
func ToHTMLContext(ctx context.Context, source string) (string, error) {
	return renderHTML(ctx, source, Options{})
}
func ToHTMLOptions(source string, options Options) (string, error) {
	return renderHTML(context.Background(), source, options)
}
func ToHTMLOptionsContext(ctx context.Context, source string, options Options) (string, error) {
	return renderHTML(ctx, source, options)
}
func ToHTMLStatic(source string) (string, error) {
	return renderHTML(context.Background(), source, Options{Mode: "static"})
}

func Parse(ctx context.Context, source string, options Options) (ParseResult, error) {
	opts, err := options.data()
	if err != nil {
		return ParseResult{}, err
	}
	var result ParseResult
	err = Call(ctx, withSource(map[string]any{"call": "parseWithDiagnostics", "options": opts}, source), &result)
	return result, err
}
func ParseAST(source string) (json.RawMessage, error) {
	result, err := Parse(context.Background(), source, Options{})
	return result.Tree, err
}
func ParseASTContext(ctx context.Context, source string) (json.RawMessage, error) {
	result, err := Parse(ctx, source, Options{})
	return result.Tree, err
}

// writerOptions returns the options the writer of target reads and refuses the
// rest. Only the Markdown export reads one, headingShift (C2-H-209).
func writerOptions(target string, opts map[string]any) (map[string]any, error) {
	read := map[string]any{}
	for name, value := range opts {
		if target != string(OutputMarkdown) || name != "headingShift" {
			return nil, errors.New("carve: this writer does not read render options")
		}
		read[name] = value
	}
	return read, nil
}

// Write sends source to the named writer registry target: "html", "markdown",
// "plain", "ansi" or "carve". The html target reads every render option,
// markdown only HeadingShift; the others refuse options. A tree that Carve
// source cannot spell is an error; WriteTree returns the output with its
// diagnostics instead.
func Write(ctx context.Context, source string, target string, options Options) (string, error) {
	if target == "html" {
		return renderHTML(ctx, source, options)
	}
	opts, err := options.data()
	if err != nil {
		return "", err
	}
	opts, err = writerOptions(target, opts)
	if err != nil {
		return "", err
	}
	parsed, err := Parse(ctx, source, Options{})
	if err != nil {
		return "", err
	}
	var result struct {
		Output string `json:"output"`
	}
	err = Call(ctx, map[string]any{"call": "write", "tree": parsed.Tree, "target": target, "options": opts}, &result)
	if unavailable(err) {
		return "", fmt.Errorf("carve: %s writer not available yet: %w", target, err)
	}
	return result.Output, err
}
func ToMarkdown(source string) (string, error) {
	return Write(context.Background(), source, "markdown", Options{})
}
func ToPlainText(source string) (string, error) {
	return Write(context.Background(), source, "plain", Options{})
}
func ToANSI(source string) (string, error) {
	return Write(context.Background(), source, "ansi", Options{})
}
func ToCarve(source string) (string, error) { return Format(context.Background(), source, false) }

func Format(ctx context.Context, source string, alignTables bool) (string, error) {
	opts := map[string]any{}
	if alignTables {
		opts["alignTables"] = true
	}
	return formatSource(ctx, source, opts)
}

func formatSource(ctx context.Context, source string, opts map[string]any) (string, error) {
	var result struct {
		Source string `json:"source"`
	}
	err := Call(ctx, withSource(map[string]any{"call": "format", "options": opts}, source), &result)
	if unavailable(err) {
		return "", fmt.Errorf("carve: carve writer not available yet: %w", err)
	}
	return result.Source, err
}

// ImportDocument imports a foreign document: "html", "gfm", "markdown"
// (CommonMark only), "djot" or "bbcode" (C2-T-003).
func ImportDocument(ctx context.Context, source, format string) (json.RawMessage, error) {
	return ImportDocumentWithOptions(ctx, source, format, nil)
}

// ImportDocumentWithOptions imports like ImportDocument and passes options to
// the engine as the import options of the call, such as "rawHtml", "adapter"
// or the HTML node budget "maxNodes" (C2-M-114).
func ImportDocumentWithOptions(ctx context.Context, source, format string, options map[string]any) (json.RawMessage, error) {
	if options == nil {
		options = map[string]any{}
	}
	var result json.RawMessage
	err := Call(ctx, map[string]any{"call": "importDocument", "source": decodeSource(source), "from": format, "options": options}, &result)
	if unavailable(err) {
		return nil, fmt.Errorf("carve: %s importer not available yet: %w", format, err)
	}
	return result, err
}
func FromHTML(source string) (json.RawMessage, error) {
	return ImportDocument(context.Background(), source, "html")
}

// FromMarkdown imports GitHub Flavored Markdown, which the 0.1 importer read.
func FromMarkdown(source string) (json.RawMessage, error) {
	return ImportDocument(context.Background(), source, "gfm")
}
