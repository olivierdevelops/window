package infra

import (
	"os"
	"strings"
	"testing"
	"time"
)

// Regression tests for PROP-2026-0003 group D (F35, F39–F49): the .capyx,
// .htmlx and .capytest compilers.

// compileCapyxT compiles a .capyx source with a timeout (F39 used to hang) and
// returns static/index.html.
func compileCapyxT(t *testing.T, src string) string {
	t.Helper()
	type res struct {
		html string
		err  error
	}
	done := make(chan res, 1)
	go func() {
		f, err := CompileCapyx(src, "/*rt*/")
		done <- res{f["static/index.html"], err}
	}()
	select {
	case r := <-done:
		if r.err != nil {
			t.Fatalf("compile: %v", r.err)
		}
		return r.html
	case <-time.After(5 * time.Second):
		t.Fatal("compiler hung")
	}
	return ""
}

// methodJS returns the emitted literal of handler method name.
func methodJS(t *testing.T, html, name string) string {
	t.Helper()
	i := strings.Index(html, name+":function(")
	if i < 0 {
		i = strings.Index(html, name+":async function(")
	}
	if i < 0 {
		t.Fatalf("method %s not emitted:\n%s", name, html)
	}
	// A method literal ends at a column-0 `}` followed by `,` (next method)
	// or `}` (end of the methods object).
	rest := html[i:]
	j := len(rest)
	for _, end := range []string{"\n},", "\n}}"} {
		if k := strings.Index(rest, end); k >= 0 && k < j {
			j = k
		}
	}
	return rest[:j]
}

// vhco:test capyx.compile -- a lone `{` in template text is literal text and never hangs the compiler (F39)
func TestCapyxLoneBraceIsText(t *testing.T) {
	html := compileCapyxT(t, "component c\n  <p>a {b} c</p>\nend\n")
	if !strings.Contains(html, `CAPYX.staticText("a {b} c")`) {
		t.Errorf("lone brace not kept as text:\n%s", html)
	}
	html = compileCapyxT(t, "component c\n  <p>Price {approx} {{ n }} x {</p>\nend\nhandler c\n  state n = 1\nend\n")
	for _, want := range []string{`CAPYX.staticText("Price {approx} ")`, `return H.n;`, `CAPYX.staticText(" x {")`} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %q in:\n%s", want, html)
		}
	}
}

// vhco:test capyx.compile -- scoped CSS handles @media/@supports nesting and leaves @keyframes/@font-face bodies alone (F40)
func TestScopeCSSNestedAtRules(t *testing.T) {
	css := `
  @media (max-width: 600px) { .x { color: red } .z, p { margin: 0 } }
  @keyframes spin { from { opacity: 0 } to { opacity: 1 } }
  @font-face { font-family: "F{x}"; src: url(f.woff) }
  @supports (display: grid) { .g { display: grid } }
  @import url("a.css");
  .y { color: blue }
  :global(body) { margin: 0 }
  .a:is(.b, .c) { color: green }
`
	got := scopeCSS(css, "cz", nil)
	want := `@media (max-width: 600px) {
.cz .x { color: red }
.cz .z, .cz p { margin: 0 }
}
@keyframes spin { from { opacity: 0 } to { opacity: 1 } }
@font-face { font-family: "F{x}"; src: url(f.woff) }
@supports (display: grid) {
.cz .g { display: grid }
}
@import url("a.css");
.cz .y { color: blue }
body { margin: 0 }
.cz .a:is(.b, .c) { color: green }
`
	if got != want {
		t.Errorf("scopeCSS:\n got: %q\nwant: %q", got, want)
	}
}

// vhco:test capyx.compile -- handler parameters and let/const/for locals shadow state of the same name (F41)
func TestCapyxHandlerLocalsShadowState(t *testing.T) {
	src := `component c
  <p>{{ filter }}</p>
end
handler c
  state filter = "all"
  state title = ""
  state n = 0
  on setFilter(filter)
    title = filter
  end
  on loc()
    let filter = 2
    n = filter
  end
  on block(ok)
    if ok
      const n = 1
      title = n
    end
    n = 3
  end
  on loop(items)
    for filter in items
      n = filter
    end
    title = filter
  end
end
`
	html := compileCapyxT(t, src)
	cases := map[string][]string{
		"setFilter": {"setFilter:function(filter){\nthis.title = filter;"},
		"loc":       {"let filter = 2;\nthis.n = filter;"},
		"block":     {"const n = 1;\nthis.title = n;\n}\nthis.n = 3;"},
		"loop":      {"for (const filter of items) {\nthis.n = filter;\n}\nthis.title = this.filter;"},
	}
	for m, wants := range cases {
		js := methodJS(t, html, m)
		for _, w := range wants {
			if !strings.Contains(js, w) {
				t.Errorf("%s: missing %q in\n%s", m, w, js)
			}
		}
	}
	if strings.ContainsAny(html, "") {
		t.Error("internal reference markers leaked into the output")
	}
}

// vhco:test capyx.compile -- identifiers inside template-literal ${…} are rewritten, the literal text is not (F42)
func TestCapyxTemplateLiteralInterpolation(t *testing.T) {
	scope := handlerScope{state: setOf("filter", "count")}
	got := translateStatement("log `filter=${filter} ${ {a: count}.a + \"}\" } count`", scope)
	want := "console.log(`filter=${" + string(refState) + "filter" + string(refEnd) + "} ${ {a: " +
		string(refState) + "count" + string(refEnd) + "}.a + \"}\" } count`);"
	if got != want {
		t.Errorf("handler:\n got %q\nwant %q", got, want)
	}
	if got := bindParams(got, ""); got != "console.log(`filter=${this.filter} ${ {a: this.count}.a + \"}\" } count`);" {
		t.Errorf("bound: %q", got)
	}
	if got := rewriteViewExpr("`${n} item${n === 1 ? '' : `s of ${total}`}`", nil); got != "`${H.n} item${H.n === 1 ? '' : `s of ${H.total}`}`" {
		t.Errorf("view: %q", got)
	}
}

// vhco:test capyx.compile -- view expressions never prefix JS keywords, standard globals, property names or number literals (F43)
func TestCapyxViewExprKeywordsAndGlobals(t *testing.T) {
	cases := map[string]string{
		"new Date(t).getFullYear()":       "new Date(H.t).getFullYear()",
		"typeof t":                        "typeof H.t",
		"encodeURIComponent(t)":           "encodeURIComponent(H.t)",
		"k in obj":                        "H.k in H.obj",
		"x instanceof Array":              "H.x instanceof Array",
		"void 0 || this":                  "void 0 || this",
		"[...items, a.b?.c]":              "[...H.items, H.a.b?.c]",
		"1e3 + 0x1f + n":                  "1e3 + 0x1f + H.n",
		"Math.max(a, Number(b))":          "Math.max(H.a, Number(H.b))",
		"Intl.NumberFormat().format(p)":   "Intl.NumberFormat().format(H.p)",
		"x === undefined ? null : true":   "H.x === undefined ? null : true",
		"JSON.stringify({ k: v }) + name": "JSON.stringify({ k: H.v }) + H.name",
		"confirm":                         "H.confirm",
	}
	for in, want := range cases {
		if got := rewriteViewExpr(in, nil); got != want {
			t.Errorf("rewriteViewExpr(%q) = %q, want %q", in, got, want)
		}
	}
}

// vhco:test capyx.compile -- `$e` in an inline event handler is the event, not a handler field (F44)
func TestCapyxEventParamIsLocal(t *testing.T) {
	got := genEventHandler("setName($e.target.value)", genCtx{locals: map[string]bool{}})
	if want := "function($e){H.setName($e.target.value);}"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

// vhco:test capyx.compile -- a <select>'s model binding is applied after its <option> children exist (F35)
func TestCapyxSelectModelAfterOptions(t *testing.T) {
	nodes, err := parseTemplate(`<select model={country}><option value="US">US</option><option value="CA">CA</option></select>`)
	if err != nil {
		t.Fatal(err)
	}
	js, err := genElement(nodes[0], genCtx{locals: map[string]bool{}})
	if err != nil {
		t.Fatal(err)
	}
	model := strings.Index(js, "CAPYX.model(")
	lastOption := strings.LastIndex(js, `CAPYX.el("option"`)
	if model < 0 || model < lastOption {
		t.Errorf("CAPYX.model must follow the options:\n%s", js)
	}
}

// vhco:test capyx.compile -- `</script>` and `<!--` in handler code cannot end or corrupt the inline script (F47)
func TestCapyxInlineScriptEscaped(t *testing.T) {
	html := compileCapyxT(t, "app \"T\" 300x300\ncomponent c\n  <p>{{ s }}</p>\nend\nhandler c\n  state s = \"</script><script>alert(1)</script><!--\"\nend\n")
	if n := strings.Count(strings.ToLower(html), "</script>"); n != 2 {
		t.Errorf("want exactly the 2 real </script> tags, found %d", n)
	}
	if !strings.Contains(html, `s:"<\/script><script>alert(1)<\/script><\!--"`) {
		t.Errorf("state literal not escaped:\n%s", html)
	}
}

// htmlxPipeline runs the full .htmlx pipeline and returns static/index.html.
func htmlxPipeline(t *testing.T, src string) (string, error) {
	t.Helper()
	lib, err := os.ReadFile("../assets/htmlx.capy")
	if err != nil {
		t.Fatal(err)
	}
	r, err := RewriteHTMLXComponents(src)
	if err != nil {
		return "", err
	}
	r, err = ExpandControlFlow(r)
	if err != nil {
		return "", err
	}
	files, err := GenerateCapyApp(string(lib), r)
	if err != nil {
		return "", err
	}
	return files["static/index.html"], nil
}

// vhco:test htmlx.compile -- a prop named `body` no longer swallows the <slot> children; hyphenated names are rejected clearly (F45)
func TestHTMLXComponentBodyPropAndNames(t *testing.T) {
	html, err := htmlxPipeline(t, `<component name="card" props="title body">
  <h3>{{ title }}</h3><p>{{ body }}</p><slot></slot>
</component>
<app title="A" width="300" height="300">
  <card title="T" body="PROP">"CHILD"</card>
</app>`)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(html, "<h3>T</h3><p>PROP</p>CHILD") {
		t.Errorf("prop/slot output wrong:\n%s", html)
	}
	_, err = RewriteHTMLXComponents("<component name=\"my-card\">\n<div></div>\n</component>\n")
	if err == nil || !strings.Contains(err.Error(), `"my-card"`) || !strings.Contains(err.Error(), `"my_card"`) {
		t.Errorf("hyphenated component name: got %v", err)
	}
	_, err = RewriteHTMLXComponents("<component name=\"card\" props=\"data-x\">\n<div></div>\n</component>\n")
	if err == nil || !strings.Contains(err.Error(), `"data-x"`) {
		t.Errorf("hyphenated prop: got %v", err)
	}
}

// vhco:test htmlx.compile -- backslash escapes in quoted text, attributes and props are decoded, then HTML-escaped (F48)
func TestHTMLXEscapesDecoded(t *testing.T) {
	html, err := htmlxPipeline(t, `<component name="card" props="title">
  <h3 title="{{ title }}">"x"</h3>
</component>
<app title="A \"q\"" width="300" height="300">
  <a href="x&y" title="a\"b">"say \"q\" \\ <b>"</a>
  <card title="x\" onmouseover=\"alert(1)">"x"</card>
</app>`)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`<title>A &quot;q&quot;</title>`,
		`<a href="x&amp;y" title="a&quot;b">say &quot;q&quot; \ &lt;b&gt;</a>`,
		`<h3 title="x&quot; onmouseover=&quot;alert(1)">`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %q in:\n%s", want, html)
		}
	}
}

// vhco:test htmlx.compile -- stray {/for}, {/if}, {#else} … outside their construct are parse errors naming the directive and line (F49)
func TestHTMLXStrayDirectives(t *testing.T) {
	cases := map[string]string{
		"{#if a == b}\nX\n{/if}\n{/for}":              "line 4: stray {/for}",
		"<p>\"x\"</p>\n{#else}":                       "line 2: stray {#else}",
		"{#for x in a, b}\n  {/if}\n{/for}":           "line 2: stray {/if}",
		"{/match}":                                    "line 1: stray {/match}",
		"{#for x in a, b}\n{#case a}\n{/for}":         "line 2: stray {#case a}",
		"{#if a == a}\nX\n{#else}\nY\n{#else}\n{/if}": "line 5: stray {#else}",
	}
	for src, want := range cases {
		_, err := ExpandControlFlow(src)
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("ExpandControlFlow(%q) error = %v, want %q", src, err, want)
		}
	}
	if out, err := ExpandControlFlow("{#if a == a}\nX\n{#else}\nY\n{/if}"); err != nil || out != "X" {
		t.Errorf("valid if/else: %q %v", out, err)
	}
}

// vhco:test capytest.parse -- expectations missing their argument are parse errors instead of always passing (F46)
func TestCapyTestExpectNeedsArgument(t *testing.T) {
	for _, step := range []string{"expect text", "expect no text", "expect state count", "expect count .item", "expect class .tab"} {
		_, err := ParseCapyTest("use ./a.capyx\nscenario \"s\"\n  mount c\n  " + step + "\n")
		if err == nil {
			t.Errorf("%q: want a parse error", step)
		}
	}
	if _, err := ParseCapyTest("use ./a.capyx\nscenario \"s\"\n  mount c\n  expect text \"0\"\n  expect state count 0\n"); err != nil {
		t.Errorf("valid suite: %v", err)
	}
}
