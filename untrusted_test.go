// Copyright (c) the go-richdoc authors.
// SPDX-License-Identifier: BSD-3-Clause

package html

import (
	"bytes"
	"strings"
	"testing"

	xhtml "golang.org/x/net/html"

	"github.com/go-richdoc/richdoc"
)

func TestLinkSchemes(t *testing.T) {
	cases := []struct {
		url  string
		keep bool
	}{
		{"http://a.example/x", true},
		{"HTTPS://a.example/x", true},
		{"mailto:a@b.example", true},
		{"MailTo:a@b.example", true},
		{"relative/path", true},
		{"./x?a=b:c", true},
		{"/abs:olute", true},
		{"#frag", true},
		{"//host/x", true},
		{"", true},
		{"javascript:alert(1)", false},
		{"JaVaScRiPt:alert(1)", false},
		{"  javascript:alert(1)", false},
		{"\x01\x02javascript:alert(1)", false},
		{"java\tscript:alert(1)", false},
		{"java\nscript:alert(1)", false},
		{"java\x00script:alert(1)", false},
		{"vbscript:x", false},
		{"data:text/html,<script>1</script>", false},
		{"data:image/png;base64,AAAA", false},
		{"file:///etc/passwd", false},
		{"ftp://h/x", false},
		{"1http://x", false},
		{":x", false},
		{"plain", true},
		{"a\x00b", false},
		{"a\x7fb", false},
		{"a\x1fb", false},
		{"a b:c", false},
	}
	for _, c := range cases {
		if got := safeLink(c.url); got != c.keep {
			t.Errorf("safeLink(%q) = %v, want %v", c.url, got, c.keep)
		}
	}
}

func TestImageSources(t *testing.T) {
	cases := []struct {
		url  string
		keep bool
	}{
		{"pic.png", true},
		{"#x", true},
		{"data:image/png;base64,AAAA", true},
		{"DATA:IMAGE/JPEG;base64,AAAA", true},
		{"data:image/gif,xx", true},
		{"data:image/svg+xml;base64,AAAA", false},
		{"data:image/pngx;base64,AA", false},
		{"data:text/html,x", false},
		{"data:,x", false},
		{"http://tracker.example/p.png", false},
		{"https://tracker.example/p.png", false},
		{"//tracker.example/p.png", false},
		{`\\tracker.example/p.png`, false},
		{"javascript:x", false},
		{"java\x00script:x", false},
		{"foo:image/png;base64,AA", false},
		{"a\x00b", false},
		{"0\x02\x00", false},
		{"a\x7fb", false},
		{"a\x1fb", false},
		{"plain", true},
	}
	for _, c := range cases {
		if got := safeImage(c.url); got != c.keep {
			t.Errorf("safeImage(%q) = %v, want %v", c.url, got, c.keep)
		}
	}
}

func hostile() *richdoc.Document {
	return &richdoc.Document{Blocks: []richdoc.Block{
		richdoc.Paragraph{Inlines: []richdoc.Inline{
			richdoc.Text{Value: "<script>alert(1)</script> "},
			richdoc.Link{URL: "javascript:alert(1)", Inlines: runs("click")},
			richdoc.Text{Value: " "},
			richdoc.Link{URL: "https://ok.example/", Inlines: runs("fine")},
			richdoc.Image{URL: "https://tracker.example/p.png", Alt: "tracked"},
			richdoc.Image{URL: "data:image/png;base64,AAAA", Alt: "inline"},
			richdoc.RawInline{Format: "html", Text: "<img src=x onerror=alert(1)>"},
		}},
		richdoc.RawBlock{Format: "html", Text: "<script>alert(2)</script>"},
		richdoc.RawBlock{Format: "svg", Text: "<svg onload=alert(3)></svg>"},
	}}
}

func TestUntrustedDropsWhatIsHostile(t *testing.T) {
	b, err := WriteWith(hostile(), WriteOptions{Untrusted: true})
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	for _, bad := range []string{"javascript:", "<script", "onerror", "onload", "tracker.example", "<svg"} {
		if strings.Contains(s, bad) {
			t.Errorf("untrusted output holds %q:\n%s", bad, s)
		}
	}
	for _, good := range []string{"click", "fine", `href="https://ok.example/"`, "data:image/png;base64,AAAA", "tracked", "&lt;script&gt;"} {
		if !strings.Contains(s, good) {
			t.Errorf("untrusted output lost %q:\n%s", good, s)
		}
	}
}

func TestTrustedIsUnchanged(t *testing.T) {
	a, err := Write(hostile())
	if err != nil {
		t.Fatal(err)
	}
	b, err := WriteWith(hostile(), WriteOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(a, b) {
		t.Error("Write and WriteWith with zero options differ")
	}
	for _, kept := range []string{"javascript:", "<script>alert(2)</script>", "<svg onload=alert(3)></svg>", "<img src=x onerror=alert(1)>", "https://tracker.example/p.png"} {
		if !strings.Contains(string(a), kept) {
			t.Errorf("the trusted writer is a fidelity writer and keeps %q", kept)
		}
	}
}

// checkSafe parses a page and fails on anything that could run or fetch.
func checkSafe(t testing.TB, page []byte) {
	t.Helper()
	doc, err := xhtml.Parse(bytes.NewReader(page))
	if err != nil {
		t.Fatalf("output does not parse: %v", err)
	}
	var walk func(*xhtml.Node)
	walk = func(n *xhtml.Node) {
		if n.Type == xhtml.ElementNode {
			switch n.Data {
			case "script", "iframe", "object", "embed", "svg", "math":
				t.Fatalf("untrusted output holds <%s>", n.Data)
			}
			for _, a := range n.Attr {
				if strings.HasPrefix(strings.ToLower(a.Key), "on") {
					t.Fatalf("untrusted output holds %s=", a.Key)
				}
				switch {
				case n.Data == "a" && a.Key == "href":
					if !safeLink(a.Val) {
						t.Fatalf("unsafe href %q", a.Val)
					}
				case n.Data == "img" && a.Key == "src":
					if !safeImage(a.Val) {
						t.Fatalf("unsafe src %q", a.Val)
					}
				}
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(doc)
}

func FuzzUntrustedWrite(f *testing.F) {
	for _, s := range []string{
		"javascript:alert(1)", " \tJaVa\nScRiPt:x", "data:text/html,<script>", "data:image/png;base64,AA",
		"http://x/", "mailto:a@b", "//h/x", "#f", "java\x00script:x", `"><script>alert(1)</script>`,
	} {
		f.Add(s, s, s)
	}
	f.Fuzz(func(t *testing.T, link, img, raw string) {
		d := &richdoc.Document{Blocks: []richdoc.Block{
			richdoc.Paragraph{Inlines: []richdoc.Inline{
				richdoc.Link{URL: link, Title: link, Inlines: runs(raw)},
				richdoc.Image{URL: img, Alt: raw, Title: raw},
				richdoc.RawInline{Format: "html", Text: raw},
			}},
			richdoc.RawBlock{Format: "html", Text: raw},
			richdoc.RawBlock{Format: "svg", Text: raw},
		}}
		b, err := WriteWith(d, WriteOptions{Untrusted: true})
		if err != nil {
			t.Fatal(err)
		}
		checkSafe(t, b)
	})
}

func benchDoc() *richdoc.Document {
	var in []richdoc.Inline
	for i := 0; i < 50; i++ {
		in = append(in, richdoc.Text{Value: "word "},
			richdoc.Link{URL: "https://example.org/a?b=c", Inlines: runs("link")},
			richdoc.Link{URL: "javascript:x", Inlines: runs("bad")})
	}
	return &richdoc.Document{Blocks: []richdoc.Block{richdoc.Paragraph{Inlines: in}}}
}

func BenchmarkWrite(b *testing.B) {
	d := benchDoc()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if _, err := WriteWith(d, WriteOptions{}); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkWriteUntrusted(b *testing.B) {
	d := benchDoc()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if _, err := WriteWith(d, WriteOptions{Untrusted: true}); err != nil {
			b.Fatal(err)
		}
	}
}
