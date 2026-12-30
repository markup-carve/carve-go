package carve

import (
	"context"
	"fmt"
	"os"
)

// LintOptions selects catalog rules and platform profiles. Rule values are
// "on" or "off"; the engine validates names and values.
type LintOptions struct {
	Rules     map[string]string
	Platforms []string
	Include   *Include
	// Extensions names the standard extensions the document is rendered with.
	// Without them, a link to an anchor an extension writes counts as broken.
	Extensions []string
}

func Lint(ctx context.Context, source string, opts LintOptions) ([]Diagnostic, error) {
	options := map[string]any{}
	if opts.Rules != nil {
		options["rules"] = opts.Rules
	}
	if opts.Platforms != nil {
		options["platforms"] = opts.Platforms
	}
	if len(opts.Extensions) > 0 {
		options["extensions"] = opts.Extensions
	}
	var result struct {
		Diagnostics []Diagnostic `json:"diagnostics"`
	}
	if opts.Include == nil {
		err := Call(ctx, withSource(map[string]any{"call": "lint", "options": options}, source), &result)
		return result.Diagnostics, err
	}
	file, err := opts.Include.guestFile()
	if err != nil {
		return nil, err
	}
	root, err := os.OpenRoot(opts.Include.Root)
	if err != nil {
		return nil, fmt.Errorf("carve: open include root: %w", err)
	}
	defer root.Close()
	options["includes"] = map[string]any{"root": "/carve-root", "file": file}
	err = callFS(ctx, withSource(map[string]any{"call": "lint", "options": options}, source), &result, confinedFS{root: root})
	return result.Diagnostics, err
}
