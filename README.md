# html

**HTML and XHTML ⇄ [richdoc](https://github.com/go-richdoc/richdoc).**
Pure Go, CGO-free, including `GOOS=js`.

```go
doc, err := html.Parse(src, html.Limits{})
page, err := html.Write(doc)
```

## Why there is a writer

⛔ **Every reader in go-richdoc reached a dead end here.** Word, Excel and
PowerPoint (`go-ooxml`), ODT, ODS, ODP and ODG (`go-odf`), Markdown, CSV, JSON,
XML, plain text, EPUB, MOBI, FB2 and email (`go-richdoc`) all arrive at the
same model — and the model had no way out to a laid-out page. Measured on
2026-11-05 with `fleetverbs`: every `ToPDF` in the fleet lives in
`go-pdfkit/convert`, and every one of them takes pictures, an SVG, a ZIP of
pictures or an XPS package. **Seventeen capabilities were missing for want of
one writer.**

A complete document and not a fragment, because the thing that lays HTML out —
[`go-pdfkit/html2pdf`](https://github.com/go-pdfkit/html2pdf) — takes a
document, and because `Parse` reads the head: the language off `<html lang>`,
the title off `<title>`, and author, description and date off `<meta name>`.

### ⛔ Writing a page that will be opened: `WriteWith(doc, WriteOptions{Untrusted: true})`

`Write` is a fidelity writer: a link's URL and a raw `html`/`svg`/`math` node go
out as the model holds them. For a document from a PDF, a mail or a stranger,
use `WriteWith` with `Untrusted`:

```go
page, err := html.WriteWith(doc, html.WriteOptions{Untrusted: true})
```

- `href` is kept only for `http`, `https`, `mailto`, relative links and
  `#fragment`; any other link (`javascript:`, `data:`, `vbscript:`, `file:`…)
  is written as its text, so the words are not lost with the URL.
- `img` `src` is kept only for a relative reference or `data:image/png`,
  `jpeg` or `gif`; an `http(s)` or protocol-relative source is dropped to the
  alt text, so opening the page sends no request to another origin.
- `RawBlock` and `RawInline` are dropped, whatever their format.
- The scheme is compared after trimming spaces and case-folding; a URL holding
  any control character, or a text that is no valid scheme before its first
  `:`, is refused. Text and attributes are escaped as in `Write`.

`FuzzUntrustedWrite` parses the output with `x/net/html` and fails on a
`script`, `iframe`, `object`, `embed`, `svg` or `math` element, an `on*`
attribute, or an `href`/`src` outside the list; its corpus is under
`testdata/fuzz/`. Added in v0.6.0 (the first fuzz input it found was a
`src` of `0\x02\x00`, which the HTML parser rewrites, so control characters are
refused rather than stripped).

### What does not survive a round trip

Named, rather than left to be discovered. `Parse` does not read these back:

- `Image`'s `Width`, `Height`, `Scale` and `Align` — **written all the same**,
  because what lays the page out does read them;
- classes everywhere except a code block's language, which survives as
  `class="language-x"` because that is the one class the parser looks for;
- `Math` and `MathBlock` carry TeX and HTML has no element for it, so they are
  written as the delimited source and come back as text;
- `Footnote` becomes a reference and a list at the end; `CrossRef` becomes a
  link to its target;
- `RawBlock` and `RawInline` are kept verbatim for `html`, `svg` and `math` —
  the three the parser itself produces — and **dropped** otherwise.

### Eight defects the tests found before this shipped

⛔ **An attribute written with `%q` can be closed by its own value.** `%q` is
*Go* quoting: a title holding a double quote came out as `he said \"no\"`, and
an HTML parser, which has never heard of a backslash escape, ends the attribute
at the second quote. On a title that is a truncated tooltip; on any attribute
it is an **injection**, because `" onload="…` closes one attribute and opens
another. Found by a round-trip comparison that was not looking for a
vulnerability.

The other three came from `FuzzWritingTwiceChangesNothing`, which asserts the
property that holds when there is no ground truth: a round trip need not be the
identity — the losses above are real — but it must reach a **fixpoint**. Once
through the pair, writing again must produce the same bytes, or every second
conversion of a file is a different file and nothing says which is right.

| what it exposed |
|---|
| two adjacent text runs each holding one space: the join wrote two, and HTML collapses them on the next read |
| a paragraph rendering to nothing but space, which the parser drops |
| a block's leading space, which the parser trims |
| **tightness written per ITEM**: an item holding a paragraph *and* a sub-list needs a `<p>`, and the parser marks the **whole list** loose the moment one item has one |
| an item whose only block renders to nothing — "empty" is what the blocks **render to**, not how many there are |
| a leading newline in a code block: HTML drops the one that opens a `<pre>`, so it has to be written twice |
| the same empty-render hole in a table cell, where a count said "not one paragraph" and the rendering said it was |

⛔ Four of those seven are one mistake in different clothes: **asking how many
blocks a container holds instead of what they render to.** `live` is the answer,
and the fuzz had to find it four times before it was written.

**68 582 727 executions, no disagreement.** All seven inputs are committed under
`testdata/fuzz/`.

This is the piece the ebook formats were missing. EPUB's content documents are
XHTML, MOBI's text is HTML, and the body of nearly every HTML email is HTML —
one reader serves all three, which is the whole argument for having a document
model at all.

## The parse is delegated, as it should be

To [`golang.org/x/net/html`](https://pkg.go.dev/golang.org/x/net/html), the
reference Go implementation of the HTML5 parsing algorithm — exactly as
[`markdown`](https://github.com/go-richdoc/markdown) delegates to goldmark and
[`rst`](https://github.com/go-richdoc/rst) to go-docutils. Nothing here
hand-rolls a tokenizer.

[go-webengine/engine](https://github.com/go-webengine/engine) builds its own
DOM from the same package, and that DOM **stays there**: it exists to carry CSS
and layout, which a document model has no use for. Checked before writing a
line of this, because the house rule is to extract from the engine rather than
to duplicate it — here there was nothing to extract, only a parser both of us
should be using.

⛔ **Parsing XHTML with the HTML parser is also the safe choice**, not a
shortcut. An XML parser reads a DOCTYPE, and a DOCTYPE is where entity
expansion and external entity references live. The HTML5 algorithm has a fixed
entity table and no DTD at all, so an EPUB cannot ask this reader to fetch a
file or to expand a billion laughs.

## What it maps onto

| | |
|---|---|
| `h1`…`h6` | a heading, with the `id` attribute as its anchor |
| `p` | a paragraph |
| `ul`, `ol`, `li` | a list; `ol`'s `start` is kept, and **tight or loose is read from the markup** — a list whose items wrap their text in `<p>` is the loose one |
| `dl`, `dt`, `dd` | a paragraph in bold, then a block quotation |
| `pre` | a code block, language from `class="language-x"`, `lang-x` or `highlight-x` |
| `blockquote` | a block quotation |
| `table` | a table: `caption`, one header row, `colspan` and `rowspan` |
| `hr` | a thematic break |
| `img` | an image |
| `a` | a link, or an **anchor** when it has an `id`/`name` and no `href` |
| `em`, `i`, `strong`, `b` | emphasis and strong |
| `del`, `s`, `strike` | strikethrough |
| `code`, `kbd`, `samp`, `tt` | inline code |
| `br` | a line break |
| `svg`, `math` | kept **verbatim** as raw content, with the format named |
| `div`, `section`, `article`, `figure`, … | transparent: the children are the content |

## ⛔ What it drops, which is the interesting part

**`script`, `style`, `noscript`, `template` and the head's own contents are
dropped completely.** They are the reason naive converters emit a page of CSS
declarations as the document's first paragraph: a stylesheet is text in the
tree like any other text, and it is not content. The test for this reads a
**real published page** — 30 898 bytes of minified Hugo output — and fails if
the word `prefers-color-scheme` or `addEventListener` reaches the document.

**Whitespace is collapsed the way HTML collapses it.** Any run of spaces, tabs
and newlines becomes one space; a block's leading and trailing space goes.

⛔ A text node of nothing but whitespace is **one space, not nothing**. The
space between `</b>` and `<i>` in `<b>a</b> <i>b</i>` is exactly such a node,
and returning nothing for it is how a reader turns two words into one. This
file's own comment claimed the defect was avoided while the code had it; the
first test run said otherwise.

⛔ **And that defect had a second half, which lived here much longer.** A text
node that *begins* with whitespace and then has content — the ` two` after
`</b>` in `<b>one</b> two` — had its leading space dropped, because the
collapser only emitted a space once it had already written something. So
`<b>one</b> two <b>three</b> four` came out as **`onetwo threefour`**: every
paragraph with an `<i>`, a `<b>`, a `<span>` or a link lost a space at each of
those boundaries, under [`epub`](https://github.com/go-richdoc/epub),
[`email`](https://github.com/go-richdoc/email) and
[`mobi`](https://github.com/go-richdoc/mobi) alike.

Nothing failed. The words were all there and two of them were stuck together,
which no block count and no substring test can see. What saw it was a **second
rendering of the same text**: Project Gutenberg's MOBI of *Pride and Prejudice*
against Gutenberg's own plain text of the same book — 125 816 words against
126 630, and 86.3% of its long sentences found verbatim. One line later:
**126 512 words, and 97.9%** (4 125 of 4 215). The table in
`TestWhitespaceIsCollapsedAndNotSwallowed` now has a case on *each* side of a
marking, because every case it had put the space in a node of its own.

**What richdoc has no word for is kept where keeping it is honest.** `svg` and
`math` become `RawBlock`/`RawInline` with the format named. `sub`, `sup`,
`mark` and `span` keep their text and lose their marking — losing the 2 of
`H2O` to say "there was a subscript here" is the worse trade.

## ⛔ The limits are the security surface

```go
html.Limits{
    MaxDepth:          256,       // our walk of the tree
    MaxNodes:          1 << 20,   // our walk of the tree
    MaxInputBytes:     64 << 20,  // the source, before it is parsed  (v0.2.0)
    MaxSourceElements: 1 << 20,   // the source, before it is parsed  (v0.2.0)
}
```

Two shapes of abuse, two numbers — then a third thing the first two cannot see.
A document a thousand elements deep is one shape; a flat document with four
million empty spans is the other, and `MaxDepth` says nothing about it.

The depth guard is **where our own recursion is**, which is the opposite of the
rule for `encoding/xml`: `x/net/html` builds its tree without recursing, so a
deep document costs it nothing and costs this package a stack. (In
[go-odf/odf](https://github.com/go-odf/odf) the decoder was the one that
recursed, and a guard in the caller never ran.)

### ⛔ Those two bound the walk, and the walk is not where the memory goes

`x/net/html` has built the **entire tree** before `conv.spend` is called once,
and it has no ceiling of its own to fall back on: its only limit is
`Tokenizer.SetMaxBuf`, which `html.Parse` does not set (x/net **v0.62.0**, the
version this module pins and the version these numbers mean: `token.go:149` and
`:1278`; `parse.go` and `node.go` hold no depth or node bound at all).

The control is two documents refused by the **same ceiling at the same
element**, the second eight times the source of the first — so nothing after
that byte should have cost anything:

| | small | 8× the source | ratio |
| --- | --- | --- | --- |
| `MaxNodes` alone | 12 063 584 | 96 063 568 | **8.0** |
| `MaxSourceElements` (v0.2.0) | 7 096 | **7 096** | **1.0** |

Refusing a hostile 3.2 MB document went from **96 MB** to **7 096 bytes**, and
the figure no longer moves with the file's size at all. One byte of source buys
**56.3** bytes of heap at the cheapest shape, 16.5 on a page of prose — so
before `MaxInputBytes` there was no bound on memory whatsoever.

⛔ **`MaxSourceElements` is its own ceiling and not a proxy for `MaxNodes`**, and
it cannot be derived from one: tags in `<head>` are never walked, so a document
can hold a million of them and reach `MaxNodes` at nearly zero. A source-side
count is therefore no lower bound on what the walk will count — and a guard that
refuses what the thing it protects would accept is worse than no guard. A test
asserts both answers to that document, because both are right: they answer two
questions.

⛔ **It counts with the tokenizer, not with a scan for `<`.** A scan counts the
`<` inside an attribute value, inside a comment and inside a `<script>`, and the
three disagree with the parser in different directions; a guard built on one
would refuse documents over their punctuation. Four such documents are in the
suite.

### ⛔ A bomb test must not be able to take the machine with it

The expensive refusal above holds about **114 MB** from the operating system, and
it runs on every CI job of every target. It now runs under a **256 MiB** heap cap
(`debug.SetMemoryLimit`, which is `GOMEMLIMIT` by another name), chosen as 2.2×
the measured figure, so a regression fails here rather than on somebody's
machine.

The shape comes from an incident in a sibling project: a test handed an
unclamped viewBox to a rasterizer, asked for about **40 GB**, and OOM-killed the
linux/amd64 CI runner — while darwin **overcommitted lazily and hid it** on the
machine it was written on. A ten-target cross-build compiles everywhere and
*runs* the tests on one target, so that did not catch it either.

⛔ **`ulimit -v` is a no-op on darwin** (RLIMIT_AS is ignored), so the shell half
of that guard protects CI and nothing locally — backwards from where a bomb gets
written. What works in both places is Go's own soft limit plus a figure read back
from `runtime.MemStats`. And the soft limit is a **GC target, not an allocation
refusal**: it holds against incremental growth (a million small nodes, which is
every bomb here) and does *nothing* against one enormous request, which only
RLIMIT_AS stops.

⛔ **And a gate that protects by avoidance hides what it avoids**, so the cap is
the *weaker* of two assertions. Under a soft limit a reader whose ceiling
regressed does not reserve more memory — it makes the collector work harder to
stay inside the limit, so the failure arrives as a test that takes minutes, and
a slow test reads as a slow machine rather than as a broken bound.

What *names* the regression is what the call asked the allocator for:
`TotalAlloc` is cumulative, so no amount of thrashing hides it, and its delta is
order-independent. Per case, measured:

| | asks for | ceiling | |
| --- | --- | --- | --- |
| the walk ceiling alone | 96 063 696 | 192 MiB | a sanity bound on the test's own input |
| the source ceiling | **7 096** | **1 MiB** | tight: a four-order jump if the pre-scan stops refusing first |

⛔ **The guards themselves are no longer here.** They live in
[`richdoc/bombtest`](https://pkg.go.dev/github.com/go-richdoc/richdoc/bombtest),
and the copy is how the mistakes got made in the first place — a `Sys` delta
that was order-dependent, a cap nobody had seen trip, a refusal assertion easy
to leave out. Three readers in this family needed the same guards, so the
questions moved into a package that **will not run a bomb which has not
answered them**: `Bound` has no defaults, and `Run` refuses *before* the bomb
allocates.

What stays here is this package's own numbers — how much each refusal
legitimately costs, which is the one thing a shared gate cannot know.

The two mistakes it now makes unavailable, both of which happened here first:

- **A cap nobody has seen trip is not a cap.** The gate's own test allocates
  past a one-byte cap and asserts it is reported; its coverage gate is what
  demanded that test, having left `Run` at 96.3% with exactly that branch unrun.
- **A delta of `Sys` is not expressible.** `Sys` never shrinks, so
  `after - before` reports what a call *added* to whatever grew the arena
  before it: the same bomb measured **94 736 400** bytes run first and
  **40 386 560** run second. `Result.Held` is absolute and `Result.Asked` is the
  difference of `TotalAlloc`, which is cumulative and therefore sound.

### The defaults come from 123 369 real files

Measured with `htmlcorpus/htmlsizeprobe --reader`, which asks **this reader**
for its verdict on every file rather than trusting a percentile:

| | p50 | p90 | p99 | p99.9 | max |
| --- | --- | --- | --- | --- | --- |
| bytes | 6 824 | 63 322 | 179 074 | 1 765 776 | **19 873 471** |
| elements | 91 | 1 218 | 3 812 | 9 794 | **98 961** |
| tokenizer depth | 7 | 15 | 33 | 329 | **3 140** |

**Every one of the 123 369 is accepted — 100.0000%.** The biggest is Chromium's
licence page at 19.87 MB, the widest is the ODF 1.3 specification at 98 961
elements, and the deepest is GNU's `bash` manual.

⛔ That last column is why the probe asks the reader. It tokenizes **3 140**
levels deep against a `MaxDepth` of **256** — so the percentile says 0.1% of
real documents are past the default, and the truth is **zero**: unclosed tags
make the tokenizer's nesting climb where the HTML5 algorithm closes them. A
default "corrected" from that column would have loosened a ceiling that was
never tight. The probe's own documentation carries the 12× gap.

Thirteen pathological documents are in the suite — unclosed tags fifty deep,
tags closed in the wrong order, forty nested tables, a comment that never
closes, a null byte, `&#x110000;` — and each must come back as a document or
as a refusal that names this package, never as a panic.

## How it is checked

- **100% of statements, no uncovered block**, race detector on, `gofmt` and
  `go vet` clean, and it builds for ten targets including `js/wasm`.
- ⛔ Three branches were **removed rather than covered**, and the reason is in
  the code beside each: the parser's own guarantees made them unreachable — a
  bare `<tr>` never arrives without its implied `tbody`, `xhtml.Parse` cannot
  fail on a `bytes.Reader`, and an element always serialises to at least its
  own tags. A branch no input can reach is a branch no test can defend.
- A **real published page** as a fixture, not only hand-written snippets:
  go-pdfkit's table detector passed every fixture and then found 588 tables in
  one real PDF.
- **A fuzz target** (`FuzzParse`, v0.1.1), which this package earns more than
  most: it reads HTML, HTML is plain text, and a fuzzer explores plain text
  cheaply — 1.5M executions produced **490 interesting inputs**, against 32 for
  the same budget on `go-richdoc/epub`'s checksummed container. Since that
  package hands this one every chapter of every publication, a tree shape that
  breaks this breaks that too.
  It asserts no panic, a document OR an error and never neither, determinism —
  the reader keeps attributes in a map, and Go randomises map iteration on
  purpose — and **both limits measured on the OUTPUT**: the node count, and the
  nesting DEPTH, which is an invariant about the returned tree that no unit case
  had stated. Nothing found.

## The rest of the family

[**richdoc**](https://github.com/go-richdoc/richdoc) is the model ·
[**markdown**](https://github.com/go-richdoc/markdown) ·
[**rst**](https://github.com/go-richdoc/rst) ·
[**latex**](https://github.com/go-richdoc/latex) ·
[**fb2**](https://github.com/go-richdoc/fb2) ·
[**data**](https://github.com/go-richdoc/data)

[**go-pdfkit**](https://github.com/go-pdfkit) composes a richdoc document into
a PDF, which is what makes HTML → PDF a two-step with no format-specific code
in between.

## Licence

BSD-3-Clause.
