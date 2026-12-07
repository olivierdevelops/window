package infra

import (
	"strings"
)

// capyx_expr.go — expression and statement translation for the .capyx language.
//
// The .capyx handler body is a tiny Python-flavoured language (if/elif/else,
// for-in, while, return, log, let, do, and bare expression statements). It
// compiles to JavaScript. The key transformation is identifier rewriting: a
// bare reference to a handler's state field (or injected port) is rewritten so
// it flows through the reactive proxy — e.g. inside a handler `count = count+1`
// becomes `this.count = this.count + 1`, and in a view `{{ count }}` becomes
// `H.count`. Object-literal keys and the property side of `a.b` are never
// rewritten, so reactivity is surgical and authoring stays clean. Handler
// parameters and `let`/`const`/`var`/`for` locals shadow state of the same name.

// rewriteIdents walks JS-ish source and, for every identifier in *value
// position*, asks resolve whether to replace it. String and comment spans are
// skipped; inside template literals only the `${…}` expressions are rewritten.
// The property side of `a.b` (but not a `...spread`), object-literal keys
// (`{ k: … }`), number literals and JS reserved words are left untouched.
func rewriteIdents(code string, resolve func(name string) (string, bool)) string {
	r := []rune(code)
	// Identifiers that are arrow-function parameters (e.g. x in `x => x.id`) are
	// locals of an inline closure and must never be rewritten to this./H. .
	return rewriteRunes(r, resolve, arrowParams(r))
}

func rewriteRunes(r []rune, resolve func(name string) (string, bool), skip map[string]bool) string {
	var b strings.Builder
	n := len(r)
	prevSig := rune(0) // previous significant (non-space) char
	prevSigAt := -1    // its index in r
	for i := 0; i < n; {
		c := r[i]
		// String literals.
		if c == '"' || c == '\'' {
			j := skipQuoted(r, i)
			b.WriteString(string(r[i:j]))
			prevSig, prevSigAt = c, j-1
			i = j
			continue
		}
		// Template literals: copy the text, rewrite each ${…} expression.
		if c == '`' {
			j, s := rewriteTemplate(r, i, resolve, skip)
			b.WriteString(s)
			prevSig, prevSigAt = c, j-1
			i = j
			continue
		}
		// Comments.
		if c == '/' && i+1 < n && r[i+1] == '/' {
			j := i
			for j < n && r[j] != '\n' {
				j++
			}
			b.WriteString(string(r[i:j]))
			i = j
			continue
		}
		if c == '/' && i+1 < n && r[i+1] == '*' {
			j := i + 2
			for j < n && !(r[j] == '*' && j+1 < n && r[j+1] == '/') {
				j++
			}
			if j < n {
				j += 2
			}
			b.WriteString(string(r[i:j]))
			i = j
			continue
		}
		// Number literals (1e3, 0x1f, 1.5): their letters are not identifiers.
		if c >= '0' && c <= '9' {
			j := i + 1
			for j < n && (isIdentPart(r[j]) || r[j] == '.') {
				j++
			}
			b.WriteString(string(r[i:j]))
			prevSig, prevSigAt = '0', j-1
			i = j
			continue
		}
		// Identifiers.
		if isIdentStart(c) {
			j := i + 1
			for j < n && isIdentPart(r[j]) {
				j++
			}
			name := string(r[i:j])
			// Look ahead/behind to classify. The last `.` of a `...` spread does
			// not make the next identifier a property name.
			afterDot := prevSig == '.' &&
				!(prevSigAt >= 2 && r[prevSigAt-1] == '.' && r[prevSigAt-2] == '.')
			// next significant char
			k := j
			for k < n && (r[k] == ' ' || r[k] == '\t') {
				k++
			}
			var nextSig rune
			if k < n {
				nextSig = r[k]
			}
			isObjKey := nextSig == ':' && (prevSig == '{' || prevSig == ',')
			if !afterDot && !isObjKey && !skip[name] && !jsReserved[name] {
				if repl, ok := resolve(name); ok {
					b.WriteString(repl)
					prevSig, prevSigAt = 'x', j-1
					i = j
					continue
				}
			}
			b.WriteString(name)
			prevSig, prevSigAt = 'x', j-1
			i = j
			continue
		}
		b.WriteRune(c)
		if c != ' ' && c != '\t' && c != '\n' && c != '\r' {
			prevSig, prevSigAt = c, i
		}
		i++
	}
	return b.String()
}

// skipQuoted returns the index just past the '…' or "…" string starting at i.
func skipQuoted(r []rune, i int) int {
	q := r[i]
	for j := i + 1; j < len(r); j++ {
		if r[j] == '\\' {
			j++
			continue
		}
		if r[j] == q {
			return j + 1
		}
	}
	return len(r)
}

// skipTemplate returns the index just past the template literal starting at i.
func skipTemplate(r []rune, i int) int {
	j := i + 1
	for j < len(r) {
		switch {
		case r[j] == '\\':
			j += 2
			continue
		case r[j] == '`':
			return j + 1
		case r[j] == '$' && j+1 < len(r) && r[j+1] == '{':
			j = matchBrace(r, j+1) + 1
			continue
		}
		j++
	}
	return len(r)
}

// matchBrace returns the index of the '}' matching the '{' at k (or len(r)),
// ignoring braces inside strings and template literals.
func matchBrace(r []rune, k int) int {
	depth := 0
	for j := k; j < len(r); j++ {
		switch r[j] {
		case '"', '\'':
			j = skipQuoted(r, j) - 1
		case '`':
			j = skipTemplate(r, j) - 1
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				return j
			}
		}
	}
	return len(r)
}

// rewriteTemplate copies the template literal starting at i, rewriting the
// identifiers of every `${…}` expression. It returns the index past the literal.
func rewriteTemplate(r []rune, i int, resolve func(name string) (string, bool), skip map[string]bool) (int, string) {
	var b strings.Builder
	b.WriteRune('`')
	n := len(r)
	j := i + 1
	for j < n {
		switch {
		case r[j] == '\\':
			end := j + 2
			if end > n {
				end = n
			}
			b.WriteString(string(r[j:end]))
			j = end
			continue
		case r[j] == '`':
			b.WriteRune('`')
			return j + 1, b.String()
		case r[j] == '$' && j+1 < n && r[j+1] == '{':
			end := matchBrace(r, j+1)
			b.WriteString("${")
			b.WriteString(rewriteRunes(r[j+2:end], resolve, skip))
			if end < n {
				b.WriteRune('}')
			}
			j = end + 1
			continue
		}
		b.WriteRune(r[j])
		j++
	}
	return n, b.String()
}

// arrowParams scans an expression for arrow-function parameter names so they
// can be excluded from identifier rewriting. It recognises both `x => …` and
// `(a, b) => …` forms.
func arrowParams(r []rune) map[string]bool {
	set := map[string]bool{}
	n := len(r)
	for i := 0; i+1 < n; i++ {
		if r[i] != '=' || r[i+1] != '>' {
			continue
		}
		j := i - 1
		for j >= 0 && (r[j] == ' ' || r[j] == '\t') {
			j--
		}
		if j < 0 {
			continue
		}
		if r[j] == ')' {
			depth := 1
			k := j - 1
			for k >= 0 {
				if r[k] == ')' {
					depth++
				} else if r[k] == '(' {
					depth--
					if depth == 0 {
						break
					}
				}
				k--
			}
			for _, name := range splitArrowParams(r[k+1 : j]) {
				set[name] = true
			}
		} else if isIdentPart(r[j]) {
			end := j + 1
			for j >= 0 && isIdentPart(r[j]) {
				j--
			}
			name := string(r[j+1 : end])
			if name != "" && isIdentStart(rune(name[0])) {
				set[name] = true
			}
		}
	}
	return set
}

// splitArrowParams extracts the leading identifier of each comma-separated
// parameter (ignoring defaults/destructuring detail).
func splitArrowParams(r []rune) []string {
	var out []string
	for _, part := range strings.Split(string(r), ",") {
		part = strings.TrimSpace(part)
		i := 0
		for i < len(part) && (part[i] == ' ' || part[i] == '.' || part[i] == '{' || part[i] == '[') {
			i++
		}
		start := i
		for i < len(part) && isIdentPart(rune(part[i])) {
			i++
		}
		if i > start {
			name := part[start:i]
			if isIdentStart(rune(name[0])) {
				out = append(out, name)
			}
		}
	}
	return out
}

func isIdentStart(c rune) bool {
	return c == '_' || c == '$' || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}

func isIdentPart(c rune) bool {
	return isIdentStart(c) || (c >= '0' && c <= '9')
}

// jsReserved are JavaScript keywords and literal words. They are never
// rewritten, in views or in handlers.
var jsReserved = setOf(
	"break", "case", "catch", "class", "const", "continue", "debugger", "default",
	"delete", "do", "else", "export", "extends", "finally", "for", "function",
	"if", "import", "in", "instanceof", "new", "return", "super", "switch",
	"this", "throw", "try", "typeof", "var", "void", "while", "with", "yield",
	"let", "static", "await", "async", "of", "enum",
	"true", "false", "null", "undefined", "NaN", "Infinity", "arguments",
)

// viewGlobals are identifiers a view may reference without them resolving to a
// handler field (standard JS builtins and a few browser globals). Names that
// are plausible state fields (confirm, name, open, status, …) are deliberately
// absent: a handler field must win.
var viewGlobals = setOf(
	"Math", "JSON", "Object", "Array", "String", "Number", "Boolean", "Date",
	"RegExp", "Map", "Set", "WeakMap", "WeakSet", "Promise", "Symbol", "BigInt",
	"Error", "TypeError", "RangeError", "Intl", "Reflect",
	"parseInt", "parseFloat", "isNaN", "isFinite",
	"encodeURIComponent", "decodeURIComponent", "encodeURI", "decodeURI",
	"console", "window", "document", "globalThis",
)

func setOf(names ...string) map[string]bool {
	m := make(map[string]bool, len(names))
	for _, n := range names {
		m[n] = true
	}
	return m
}

// rewriteViewExpr prefixes handler-field references with `H.`, leaving loop
// variables (locals), keywords, globals and literals alone.
func rewriteViewExpr(expr string, locals map[string]bool) string {
	return rewriteIdents(expr, func(name string) (string, bool) {
		if locals[name] || viewGlobals[name] {
			return "", false
		}
		return "H." + name, true
	})
}

// handlerScope captures the names that should be rewritten inside a handler
// method body: state fields map to `this.X`, injected ports to `this.$ports.X`.
// locals (parameters and declared variables) shadow both.
type handlerScope struct {
	state  map[string]bool
	ports  map[string]bool
	locals map[string]bool
}

func (s handlerScope) resolve(name string) (string, bool) {
	if s.locals[name] {
		return "", false
	}
	// The method's parameter list is not known while its body is translated,
	// so state/port references are emitted as markers; bindParams (called when
	// the method literal is emitted) turns them into `this.X` / `this.$ports.X`
	// or, when a parameter of that name shadows them, back into the bare name.
	if s.state[name] {
		return string(refState) + name + string(refEnd), true
	}
	if s.ports[name] {
		return string(refPort) + name + string(refEnd), true
	}
	return "", false
}

// Private-use runes delimiting a pending state/port reference in a translated
// method body. They never survive into emitted JavaScript (see bindParams).
const (
	refState = ''
	refPort  = ''
	refEnd   = ''
)

// bindParams resolves the pending references in a translated method body:
// a reference whose name is one of the method's parameters stays a bare name
// (`on setFilter(filter)` → `filter`); others become `this.X` (state) or
// `this.$ports.X` (port).
func bindParams(body, args string) string {
	if !strings.ContainsRune(body, refEnd) {
		return body
	}
	params := setOf(declNames(args)...)
	var b strings.Builder
	r := []rune(body)
	for i := 0; i < len(r); i++ {
		c := r[i]
		if c != refState && c != refPort {
			b.WriteRune(c)
			continue
		}
		j := i + 1
		for j < len(r) && r[j] != refEnd {
			j++
		}
		name := string(r[i+1 : j])
		switch {
		case params[name]:
			b.WriteString(name)
		case c == refState:
			b.WriteString("this." + name)
		default:
			b.WriteString("this.$ports." + name)
		}
		i = j
	}
	return b.String()
}

// declNames lists the names bound by a declaration list or parameter list:
// `a = 1, b`, `...rest`, `{x, y: z}`, `[p, q]`.
func declNames(s string) []string {
	var out []string
	for _, part := range splitTopLevel(s, ',') {
		part = strings.TrimLeft(strings.TrimSpace(part), ".")
		if part == "" {
			continue
		}
		if part[0] == '{' || part[0] == '[' {
			out = append(out, patternNames(part)...)
			continue
		}
		r := []rune(part)
		i := 0
		for i < len(r) && isIdentPart(r[i]) {
			i++
		}
		if i > 0 && isIdentStart(r[0]) {
			out = append(out, string(r[:i]))
		}
	}
	return out
}

// patternNames lists the binding names in a destructuring pattern: every
// identifier that is not an object key (followed by ':') and not part of a
// default value.
func patternNames(p string) []string {
	r := []rune(p)
	end := len(r)
	if r[0] == '{' || r[0] == '[' {
		if m := matchBracket(r, 0); m < end {
			end = m + 1
		}
	}
	var out []string
	inDefault := false
	for i := 0; i < end; {
		c := r[i]
		switch {
		case c == '=':
			inDefault = true
			i++
		case c == ',' || c == '{' || c == '[' || c == '}' || c == ']':
			inDefault = false
			i++
		case isIdentStart(c):
			j := i
			for j < end && isIdentPart(r[j]) {
				j++
			}
			k := j
			for k < end && r[k] == ' ' {
				k++
			}
			if !inDefault && (k >= end || r[k] != ':') {
				out = append(out, string(r[i:j]))
			}
			i = j
		default:
			i++
		}
	}
	return out
}

// matchBracket returns the index of the bracket closing the one at k.
func matchBracket(r []rune, k int) int {
	depth := 0
	for j := k; j < len(r); j++ {
		switch r[j] {
		case '{', '[', '(':
			depth++
		case '}', ']', ')':
			depth--
			if depth == 0 {
				return j
			}
		}
	}
	return len(r)
}

// splitTopLevel splits s at sep characters that are not nested in brackets
// or strings.
func splitTopLevel(s string, sep rune) []string {
	var parts []string
	r := []rune(s)
	depth, start := 0, 0
	for i := 0; i < len(r); i++ {
		switch c := r[i]; {
		case c == '"' || c == '\'':
			i = skipQuoted(r, i) - 1
		case c == '`':
			i = skipTemplate(r, i) - 1
		case c == '(' || c == '[' || c == '{':
			depth++
		case c == ')' || c == ']' || c == '}':
			depth--
		case c == sep && depth == 0:
			parts = append(parts, string(r[start:i]))
			start = i + 1
		}
	}
	return append(parts, string(r[start:]))
}

// declaredBy returns the names a statement line declares: `let/const/var …`,
// and the loop variables of `for v in …` / `for (let i = 0; …)`.
func declaredBy(line string) []string {
	for _, kw := range []string{"let ", "const ", "var "} {
		if strings.HasPrefix(line, kw) {
			return declNames(strings.TrimSpace(line[len(kw):]))
		}
	}
	if strings.HasPrefix(line, "for ") {
		rest := strings.TrimSpace(line[4:])
		inner := strings.TrimSpace(strings.TrimPrefix(rest, "("))
		for _, kw := range []string{"let ", "const ", "var "} {
			if strings.HasPrefix(inner, kw) {
				head := inner[len(kw):]
				if i := strings.IndexByte(head, ';'); i >= 0 {
					head = head[:i]
				}
				for _, sep := range []string{" of ", " in "} {
					if i := strings.Index(head, sep); i >= 0 {
						head = head[:i]
					}
				}
				return declNames(head)
			}
		}
		if idx := strings.Index(rest, " in "); idx >= 0 && !strings.HasPrefix(rest, "(") {
			return declNames(strings.TrimSpace(rest[:idx]))
		}
	}
	return nil
}

// translateStatements compiles indented handler-body lines into a JS block.
// Returns the body source and whether it must be async (contains `await`).
// Declared locals are block-scoped: a name declared inside an if/for/while
// block shadows state only until that block's `end`.
func translateStatements(lines []string, scope handlerScope) (string, bool) {
	var b strings.Builder
	async := false
	frames := []map[string]bool{{}}
	current := func() handlerScope {
		locals := map[string]bool{}
		for k := range scope.locals {
			locals[k] = true
		}
		for _, f := range frames {
			for k := range f {
				locals[k] = true
			}
		}
		return handlerScope{state: scope.state, ports: scope.ports, locals: locals}
	}
	push := func(names []string) {
		f := map[string]bool{}
		for _, n := range names {
			f[n] = true
		}
		frames = append(frames, f)
	}
	pop := func() {
		if len(frames) > 1 {
			frames = frames[:len(frames)-1]
		}
	}
	for _, raw := range lines {
		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "#") {
			b.WriteString("// " + strings.TrimPrefix(line, "#") + "\n")
			continue
		}
		if strings.Contains(line, "await ") || strings.HasPrefix(line, "await") {
			async = true
		}
		var js string
		switch {
		case line == "end":
			pop()
			js = translateStatement(line, current())
		case line == "else" || strings.HasPrefix(line, "elif "):
			pop()
			js = translateStatement(line, current())
			push(nil)
		case strings.HasPrefix(line, "if ") || strings.HasPrefix(line, "while "):
			js = translateStatement(line, current())
			push(nil)
		case strings.HasPrefix(line, "for "):
			if rest := strings.TrimSpace(line[4:]); strings.HasPrefix(rest, "(") || !strings.Contains(rest, " in ") {
				// C-style header: its declarations are visible in the header.
				push(declaredBy(line))
				js = translateStatement(line, current())
			} else {
				// `for v in it`: `it` is evaluated outside the loop scope.
				js = translateStatement(line, current())
				push(declaredBy(line))
			}
		default:
			if names := declaredBy(line); len(names) > 0 {
				for _, n := range names {
					frames[len(frames)-1][n] = true
				}
			}
			js = translateStatement(line, current())
		}
		b.WriteString(js + "\n")
	}
	return b.String(), async
}

func translateStatement(line string, scope handlerScope) string {
	rw := func(s string) string { return rewriteIdents(s, scope.resolve) }
	switch {
	case line == "end":
		return "}"
	case line == "else":
		return "} else {"
	case strings.HasPrefix(line, "elif "):
		return "} else if (" + rw(strings.TrimSpace(line[5:])) + ") {"
	case strings.HasPrefix(line, "if "):
		return "if (" + rw(strings.TrimSpace(line[3:])) + ") {"
	case strings.HasPrefix(line, "while "):
		return "while (" + rw(strings.TrimSpace(line[6:])) + ") {"
	case strings.HasPrefix(line, "for "):
		rest := strings.TrimSpace(line[4:])
		if idx := strings.Index(rest, " in "); idx >= 0 && !strings.HasPrefix(rest, "(") {
			v := strings.TrimSpace(rest[:idx])
			it := strings.TrimSpace(rest[idx+4:])
			return "for (const " + v + " of " + rw(it) + ") {"
		}
		if strings.HasPrefix(rest, "(") && strings.HasSuffix(rest, ")") {
			rest = rest[1 : len(rest)-1]
		}
		return "for (" + rw(rest) + ") {"
	case strings.HasPrefix(line, "return "):
		return "return " + rw(strings.TrimSpace(line[7:])) + ";"
	case line == "return":
		return "return;"
	case strings.HasPrefix(line, "log "):
		return "console.log(" + rw(strings.TrimSpace(line[4:])) + ");"
	case strings.HasPrefix(line, "let "):
		return "let " + rw(strings.TrimSpace(line[4:])) + ";"
	case strings.HasPrefix(line, "do "):
		return rw(strings.TrimSpace(line[3:])) + ";"
	default:
		return rw(line) + ";"
	}
}
