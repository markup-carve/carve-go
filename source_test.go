package carve

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const (
	invalidSource = "a\xe2\x82b"
	invalidText   = "a\ufffdb"
)

func textOf(t *testing.T, tree json.RawMessage) (text string, srcLength, endOffset int) {
	t.Helper()
	var doc struct {
		SrcByteLength int `json:"srcByteLength"`
		Children      []struct {
			Children []struct {
				Value string `json:"value"`
				Pos   struct {
					EndOffset int `json:"endOffset"`
				} `json:"pos"`
			} `json:"children"`
		} `json:"children"`
	}
	if err := json.Unmarshal(tree, &doc); err != nil {
		t.Fatal(err)
	}
	if len(doc.Children) != 1 || len(doc.Children[0].Children) != 1 {
		t.Fatalf("tree = %s", tree)
	}
	node := doc.Children[0].Children[0]
	return node.Value, doc.SrcByteLength, node.Pos.EndOffset
}

func TestInvalidUTF8KeepsTextAndPositions(t *testing.T) {
	tree, err := ParseAST(invalidSource)
	if err != nil {
		t.Fatal(err)
	}
	if text, length, end := textOf(t, tree); text != invalidText || length != 4 || end != 4 {
		t.Fatalf("text %q, srcByteLength %d, endOffset %d", text, length, end)
	}
}

func TestInvalidUTF8InSourceCalls(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	inc := Include{Root: root, SourcePath: filepath.Join(root, "main.crv")}
	included := func(format OutputFormat) func(string) (string, error) {
		return func(source string) (string, error) {
			result, err := RenderWithIncludes(source, format, Options{}, inc)
			return result.Output, err
		}
	}
	imported := func(format string) func(string) (string, error) {
		return func(source string) (string, error) {
			record, err := ImportDocument(ctx, source, format)
			return string(record), err
		}
	}
	for name, call := range map[string]func(string) (string, error){
		"ToHTML": ToHTML,
		"RenderWithDiagnostics": func(source string) (string, error) {
			result, err := RenderWithDiagnostics(ctx, source, Options{})
			return result.HTML, err
		},
		"ToMarkdown":        ToMarkdown,
		"ToPlainText":       ToPlainText,
		"ToANSI":            ToANSI,
		"ToCarve":           ToCarve,
		"includes html":     included(OutputHTML),
		"includes markdown": included(OutputMarkdown),
		"import html":       imported("html"),
		"import gfm":        imported("gfm"),
		"import markdown":   imported("markdown"),
		"import djot":       imported("djot"),
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			got, err := call(invalidSource)
			if err != nil || !strings.Contains(got, invalidText) {
				t.Errorf("got %q, %v; want it to hold %q", got, err, invalidText)
			}
		})
	}
}

func TestInvalidUTF8LintRanges(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "main.crv"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	inc := &Include{Root: root, SourcePath: filepath.Join(root, "main.crv")}
	const missing = "[x][nope]"
	for _, include := range []*Include{nil, inc} {
		source := invalidSource + "\n\n" + missing + "\n"
		found, err := Lint(context.Background(), source, LintOptions{Include: include})
		if err != nil {
			t.Fatal(err)
		}
		if len(found) != 1 || found[0].Range == nil {
			t.Fatalf("diagnostics = %+v", found)
		}
		if r := found[0].Range; r.EndOffset > len(source) || !strings.HasPrefix(source[r.StartOffset:], missing) {
			t.Errorf("range %+v does not start at %q", *r, missing)
		}
	}
}

func TestDecodeSourceMatchesEngine(t *testing.T) {
	var source strings.Builder
	bytes := []string{"\x7f", "\x80", "\x8f", "\x90", "\x9f", "\xa0", "\xbf", "\xc0", "\xc2", "\xe0", "\xe2", "\xed", "\xf0", "\xf1", "\xf4", "\xf5", "\xff"}
	for _, a := range bytes {
		for _, b := range bytes {
			for _, c := range bytes {
				source.WriteString("x" + a + b + c + "x" + a + b + c + "\x80")
			}
		}
	}
	tree, err := ParseAST(source.String())
	if err != nil {
		t.Fatal(err)
	}
	if text, _, _ := textOf(t, tree); decodeSource(source.String()) != text {
		t.Error("decodeSource and the engine disagree")
	}
	for _, valid := range []string{"", "a\ufffdb", "\u20ac"} {
		if got := decodeSource(valid); got != valid {
			t.Errorf("decodeSource(%q) = %q", valid, got)
		}
	}
	if got := decodeSource("a\xf0\x9f\x98"); got != "a\ufffd" {
		t.Errorf("truncated source = %q", got)
	}
}

func TestLargeInvalidSourceTravelsAsText(t *testing.T) {
	filler := strings.Repeat("x", maxListedSource-len(invalidSource))
	if _, listed := withSource(map[string]any{}, filler+invalidSource)["sourceBytes"]; !listed {
		t.Error("a source at the limit is not listed")
	}
	if got := withSource(map[string]any{}, "x"+filler+invalidSource)["source"]; got != "x"+filler+invalidText {
		t.Error("a source above the limit is not decoded text")
	}
}
