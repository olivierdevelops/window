// capyx_runtime_test.js — JavaScriptCore tests for assets/capyx_runtime.js
// and assets/capyx_dom_shim.js (PROP-2026-0003 F30–F34, F38). Loaded after
// jsc_prelude.js, the DOM shim and the runtime. View code is written the way
// infra/capyx_template.go emits it (CAPYX.when/each/text with an `H` handler).
var C = CAPYX;

function mountInto(node) {
  var root = document.createElement("div");
  root.appendChild(node);
  return root;
}
function txt(root) { return root.textContent; }

// ── F30: disposed effects never run ─────────────────────────────────────────
check("F30 if-guarded field read survives the guard becoming false", function () {
  var H = C.reactive({ user: { name: "ann" } });
  var root = mountInto(C.when(function () { return (H.user) ? 0 : 1; }, [
    function () { return C.el("p", function (__n) { __n.appendChild(C.text(function () { return H.user.name; })); }); },
    function () { return null; },
  ]));
  eq(txt(root), "ann", "before");
  H.user = null;
  eq(txt(root), "", "after user=null");
  H.user = { name: "bob" };
  eq(txt(root), "bob", "after user=bob");
});

check("F30 nested if: inner bindings die with the outer branch", function () {
  var H = C.reactive({ a: { x: "1" }, b: true });
  var root = mountInto(C.when(function () { return (H.a) ? 0 : 1; }, [
    function () {
      return C.when(function () { return (H.b) ? 0 : 1; }, [
        function () { return C.text(function () { return H.a.x; }); },
        function () { return null; },
      ]);
    },
    function () { return null; },
  ]));
  eq(txt(root), "1");
  H.a = null;
  eq(txt(root), "");
});

check("F30 a disposed effect does nothing when run", function () {
  var H = C.reactive({ v: 1 });
  var runs = 0;
  var scope = [];
  var e;
  // effects created inside a when-branch are disposed with it
  var root = mountInto(C.when(function () { return H.v > 0 ? 0 : 1; }, [
    function () { e = C.effect(function () { runs++; return H.v; }); return null; },
    function () { return null; },
  ]));
  var before = runs;
  H.v = -1; // branch switches: e disposed
  var after = runs;
  e.run();
  eq(runs, after, "runs after manual run of disposed effect");
  return before >= 1;
});

check("F30/F33 {#if}{#for}…{/for}{/if}: the list leaves with its branch", function () {
  var H = C.reactive({ show: true, items: ["a", "b"] });
  var root = mountInto(C.when(function () { return (H.show) ? 0 : 1; }, [
    function () {
      return C.each(function () { return H.items; },
        function (t) { return (t && t.id != null) ? t.id : t; },
        function (t, $i) { return C.el("li", function (__n) { __n.appendChild(C.staticText(t)); }); }, null);
    },
    function () { return null; },
  ]));
  eq(txt(root), "ab");
  H.show = false;
  eq(txt(root), "", "hidden");
  H.items.push("c");
  eq(txt(root), "", "hidden after push");
  H.show = true;
  eq(txt(root), "abc", "shown again");
});

check("F30/F33 {#for}{#if}…{/if}{/for}: removing a row removes its branch", function () {
  var H = C.reactive({ items: [{ id: 1, on: true, n: "a" }, { id: 2, on: true, n: "b" }] });
  var root = mountInto(C.each(function () { return H.items; },
    function (t) { return (t && t.id != null) ? t.id : t; },
    function (t, $i) {
      return C.when(function () { return (t.on) ? 0 : 1; }, [
        function () { return C.text(function () { return t.n; }); },
        function () { return null; },
      ]);
    }, null));
  eq(txt(root), "ab");
  H.items.shift();
  eq(txt(root), "b", "after shift");
  H.items[0].on = false;
  eq(txt(root), "", "after hiding b");
});

// ── F31: pop / shift / splice on bound lists ────────────────────────────────
function listView(H, field) {
  return C.each(function () { return H[field]; },
    function (it) { return (it && it.id != null) ? it.id : it; },
    function (it, $i) { return C.el("li", function (__n) { __n.appendChild(C.text(function () { return it.name; })); }); },
    null);
}

check("F31 pop/shift/splice on an object list", function () {
  var H = C.reactive({ items: [{ id: 1, name: "a" }, { id: 2, name: "b" }, { id: 3, name: "c" }, { id: 4, name: "d" }] });
  var root = mountInto(listView(H, "items"));
  eq(txt(root), "abcd");
  H.items.pop();
  eq(txt(root), "abc", "after pop");
  H.items.shift();
  eq(txt(root), "bc", "after shift");
  H.items.splice(0, 1, { id: 9, name: "z" }, { id: 8, name: "y" });
  eq(txt(root), "zyc", "after splice");
  H.items.unshift({ id: 7, name: "x" });
  eq(txt(root), "xzyc", "after unshift");
  H.items.reverse();
  eq(txt(root), "cyzx", "after reverse");
});

check("F31 list effect runs once per array mutation, on the settled array", function () {
  var H = C.reactive({ items: [1, 2, 3, 4] });
  var lens = [];
  C.effect(function () { lens.push(H.items.length + ":" + H.items.join(",")); });
  lens.length = 0;
  H.items.shift();
  eq(lens.join(" | "), "3:2,3,4");
});

// ── F32: $i stays current; duplicate primitives ─────────────────────────────
check("F32 $i is the current index after a removal", function () {
  var H = C.reactive({ items: [{ id: 1, name: "a" }, { id: 2, name: "b" }, { id: 3, name: "c" }] });
  var rows = [];
  var root = mountInto(C.each(function () { return H.items; },
    function (t) { return (t && t.id != null) ? t.id : t; },
    function (t, $i) {
      return C.el("li", function (__n) {
        __n.appendChild(C.text(function () { return $i + "=" + t.name + ";"; }));
        C.on(__n, "click", function ($e) { H.items.splice($i, 1); });
      });
    }, null));
  eq(txt(root), "0=a;1=b;2=c;");
  H.items.splice(0, 1);
  eq(txt(root), "0=b;1=c;", "after removing a");
  // click the row now showing "1=c": must remove c, not something else
  var lis = root.querySelectorAll("li");
  lis[1].dispatch("click");
  eq(txt(root), "0=b;", "after clicking c");
});

check("F32 duplicate primitive values each get a row", function () {
  var H = C.reactive({ tags: ["a", "a", "b"] });
  var root = mountInto(C.each(function () { return H.tags; },
    function (t) { return (t && t.id != null) ? t.id : t; },
    function (t, $i) { return C.el("li", function (__n) { __n.appendChild(C.staticText(t)); }); }, null));
  eq(root.querySelectorAll("li").length, 3, "rows");
  eq(txt(root), "aab");
  H.tags.push("a");
  eq(txt(root), "aaba", "after push a");
  H.tags.splice(0, 1);
  eq(txt(root), "aba", "after removing first a");
});

// ── F33: region disposes the previous render's effects ──────────────────────
check("F33 region keeps only the current render's effects", function () {
  var H = C.reactive({ k: 0, v: "x" });
  var runs = 0;
  var root = mountInto(C.region(function () {
    var k = H.k;
    return C.text(function () { runs++; return k + H.v; });
  }));
  H.k = 1;
  H.k = 2;
  eq(txt(root), "2x");
  runs = 0;
  H.v = "y";
  eq(txt(root), "2y");
  eq(runs, 1, "inner effect runs per change");
});

// ── F34: Object.keys / `in` are reactive ────────────────────────────────────
check("F34 Object.keys view updates when keys are added and deleted", function () {
  var H = C.reactive({ m: { a: 1 } });
  var root = mountInto(C.text(function () { return Object.keys(H.m).join(","); }));
  eq(txt(root), "a");
  H.m.b = 2;
  eq(txt(root), "a,b", "after add");
  delete H.m.a;
  eq(txt(root), "b", "after delete");
});

check("F34 `in` check updates when the key appears", function () {
  var H = C.reactive({ m: {} });
  var root = mountInto(C.text(function () { return ("x" in H.m) ? "yes" : "no"; }));
  eq(txt(root), "no");
  H.m.x = 1;
  eq(txt(root), "yes");
});

check("F34 for-in view updates", function () {
  var H = C.reactive({ m: { a: 1 } });
  var root = mountInto(C.text(function () { var s = ""; for (var k in H.m) s += k; return s; }));
  H.m.z = 1;
  eq(txt(root), "az");
});

// ── F38: DOM shim matches the DOM ───────────────────────────────────────────
check("F38 querySelectorAll does not include the element itself", function () {
  var ul = document.createElement("ul");
  ul.appendChild(document.createElement("li"));
  eq(ul.querySelectorAll("ul").length, 0, "self match");
  eq(ul.querySelectorAll("li").length, 1, "child match");
  eq(ul.querySelectorAll("*").length, 1, "* match");
  ul.className = "list";
  eq(ul.querySelector(".list"), null, "class self match");
});

check("F38 events bubble to ancestors", function () {
  var outer = document.createElement("div");
  var btn = document.createElement("button");
  outer.appendChild(btn);
  var seen = [];
  outer.addEventListener("click", function (e) { seen.push("outer:" + (e.target === btn) + ":" + (e.currentTarget === outer)); });
  btn.addEventListener("click", function (e) { seen.push("btn"); });
  btn.dispatch("click");
  eq(seen.join(","), "btn,outer:true:true");
});

check("F38 stopPropagation stops bubbling", function () {
  var outer = document.createElement("div");
  var btn = document.createElement("button");
  outer.appendChild(btn);
  var outerRan = false;
  outer.addEventListener("click", function () { outerRan = true; });
  btn.addEventListener("click", function (e) { e.stopPropagation(); });
  btn.dispatch("click");
  eq(outerRan, false, "outer ran");
});

check("F38 preventDefault sets defaultPrevented and dispatchEvent returns false", function () {
  var a = document.createElement("a");
  a.addEventListener("click", function (e) { e.preventDefault(); });
  var ev = a.dispatch("click");
  eq(ev.defaultPrevented, true, "defaultPrevented");
  var ev2 = new Event("click", { bubbles: true, cancelable: true });
  eq(a.dispatchEvent(ev2), false, "dispatchEvent result");
});

check("F38 removeEventListener removes the listener", function () {
  var b = document.createElement("button");
  var n = 0;
  function f() { n++; }
  b.addEventListener("click", f);
  b.removeEventListener("click", f);
  b.dispatch("click");
  eq(n, 0);
});

check("F38 classList changes are reflected in getAttribute('class')", function () {
  var d = document.createElement("div");
  eq(d.getAttribute("class"), null, "no class attr");
  d.classList.add("a");
  eq(d.getAttribute("class"), "a", "after add");
  d.classList.toggle("b", true);
  eq(d.getAttribute("class"), "a b", "after toggle");
  d.classList.remove("a");
  eq(d.getAttribute("class"), "b", "after remove");
  // the runtime's class: binding uses toggle
  var H = C.reactive({ on: false });
  var p = C.el("p", function (__n) { C.cls(__n, "hot", function () { return H.on; }); });
  H.on = true;
  eq(p.getAttribute("class"), "hot", "cls binding");
});

finish();
