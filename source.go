package carve

import (
	"strings"
	"unicode/utf8"
)

// maxListedSource bounds a source sent as a list: the engine spends far more
// memory on a listed byte than on text and would run out at a few megabytes.
const maxListedSource = 1 << 20

// withSource adds a Carve source to a request. JSON text cannot hold invalid
// UTF-8, so such a source travels as the byte list sourceBytes (C2-B-218).
// Above maxListedSource it is decoded here, and positions count each U+FFFD as
// three bytes.
func withSource(request map[string]any, source string) map[string]any {
	if len(source) > maxListedSource || utf8.ValidString(source) {
		request["source"] = decodeSource(source)
		return request
	}
	// A []byte would encode as base64.
	list := make([]uint16, len(source))
	for i := range len(source) {
		list[i] = uint16(source[i])
	}
	request["sourceBytes"] = list
	return request
}

// decodeSource replaces each maximal invalid part of source with one U+FFFD,
// as the engine does for sourceBytes. importDocument takes text only.
func decodeSource(source string) string {
	if utf8.ValidString(source) {
		return source
	}
	var out strings.Builder
	out.Grow(len(source))
	for len(source) > 0 {
		r, size := utf8.DecodeRuneInString(source)
		if r == utf8.RuneError && size == 1 {
			for size < len(source) && !utf8.FullRuneInString(source[:size+1]) {
				size++
			}
		}
		out.WriteRune(r)
		source = source[size:]
	}
	return out.String()
}
