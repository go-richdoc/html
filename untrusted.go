// Copyright (c) the go-richdoc authors.
// SPDX-License-Identifier: BSD-3-Clause

package html

import "strings"

// urlKind says what a URL is once a browser would have read it.
type urlKind int

const (
	urlRefused  urlKind = iota // holds a control character
	urlRelative                // no scheme: a path, a query or a #fragment
	urlNetwork                 // protocol-relative: //host/path
	urlScheme                  // a scheme, returned lowercased beside it
)

// classify reads a URL: surrounding spaces are trimmed, any control character
// refuses it, and the text before the first ':' (when no '/', '?', '#' or
// backslash comes first) is the scheme. It returns the lowercased scheme and
// the text after the colon.
//
// ⛔ The scheme is NOT checked for being well formed: the callers compare it
// with a short allow-list, and "java script", "1http" or "" are on no list.
func classify(raw string) (kind urlKind, scheme, rest string) {
	// A control character ANYWHERE, tab and line breaks included, makes the
	// URL something no author wrote. A browser would strip some of them and
	// the HTML parser rewrites others (NUL becomes U+FFFD), so what we judge
	// and what the browser reads could differ; refusing them removes the gap.
	for _, r := range raw {
		if r < 0x20 || r == 0x7f {
			return urlRefused, "", ""
		}
	}
	s := strings.Trim(raw, " ")
	if strings.HasPrefix(s, "//") || strings.HasPrefix(s, `\\`) || strings.HasPrefix(s, `/\`) || strings.HasPrefix(s, `\/`) {
		return urlNetwork, "", s
	}
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case ':':
			return urlScheme, strings.ToLower(s[:i]), s[i+1:]
		case '/', '?', '#', '\\':
			return urlRelative, "", s
		}
	}
	return urlRelative, "", s
}

// safeLink says whether an untrusted document may link to raw.
func safeLink(raw string) bool {
	kind, scheme, _ := classify(raw)
	switch kind {
	case urlRelative, urlNetwork:
		return true
	case urlScheme:
		return scheme == "http" || scheme == "https" || scheme == "mailto"
	}
	return false
}

// safeImage says whether an untrusted document may show raw as a picture: a
// relative reference, or an inline png, jpeg or gif. Nothing that names
// another host, because opening the page would then send a request there.
func safeImage(raw string) bool {
	kind, scheme, rest := classify(raw)
	switch kind {
	case urlRelative:
		return true
	case urlScheme:
		if scheme != "data" {
			return false
		}
		r := strings.ToLower(rest)
		for _, t := range []string{"image/png", "image/jpeg", "image/gif"} {
			if strings.HasPrefix(r, t+";") || strings.HasPrefix(r, t+",") {
				return true
			}
		}
	}
	return false
}
