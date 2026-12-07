// capyx_runtime.js — fine-grained reactive runtime for .capyx apps.
//
// A tiny signals core (track/trigger over reactive proxies) plus DOM binding
// helpers the compiler targets. The design goal of the .capyx VHCO model is
// surgical updates: mutating one field re-runs only the effects that read that
// field, never re-rendering a whole element. Each {{ expr }}, class:x={…} and
// attr={…} compiles to its own effect; {#for}/{#if}/{#match} compile to dynamic
// regions whose control effect tracks only the condition, while inner bindings
// own their own effects.
(function (global) {
  "use strict";

  // ── Reactive core ──────────────────────────────────────────────────────────
  var activeEffect = null;
  var activeScope = null;
  var targetMap = new WeakMap(); // target -> (key -> Set<effect>)
  var proxyMap = new WeakMap(); // raw -> proxy
  var rawMap = new WeakMap(); // proxy -> raw
  var ITER = Symbol("iter"); // structural (length/keys) dependency key

  function track(target, key) {
    if (!activeEffect) return;
    var deps = targetMap.get(target);
    if (!deps) {
      deps = new Map();
      targetMap.set(target, deps);
    }
    var dep = deps.get(key);
    if (!dep) {
      dep = new Set();
      deps.set(key, dep);
    }
    dep.add(activeEffect);
    activeEffect.deps.push(dep);
  }

  function trigger(target, key) {
    var deps = targetMap.get(target);
    if (!deps) return;
    var run = new Set();
    var dep = deps.get(key);
    if (dep) dep.forEach(function (e) { run.add(e); });
    if (key === ITER) {
      // structural change: nothing extra
    } else {
      var iter = deps.get(ITER);
      if (iter && (key === "length" || typeof key === "number")) {
        iter.forEach(function (e) { run.add(e); });
      }
    }
    if (batchDepth > 0) {
      run.forEach(function (e) { pending.add(e); });
      return;
    }
    run.forEach(function (e) { e.run(); });
  }

  // Batching: array mutators (pop/shift/splice/…) make several writes; the
  // effects they trigger run once, after the array has settled, so no effect
  // sees a stale length or a hole mid-mutation.
  var batchDepth = 0;
  var pending = new Set();

  function batch(fn) {
    batchDepth++;
    try {
      return fn();
    } finally {
      batchDepth--;
      if (batchDepth === 0) flush();
    }
  }

  function flush() {
    while (pending.size) {
      var run = Array.from(pending);
      pending.clear();
      for (var i = 0; i < run.length; i++) run[i].run();
    }
  }

  var ARRAY_MUTATORS = {
    push: 1, pop: 1, shift: 1, unshift: 1, splice: 1,
    sort: 1, reverse: 1, fill: 1, copyWithin: 1,
  };
  var batchedMethods = new WeakMap(); // native method -> batched wrapper

  function batchedMethod(fn) {
    var w = batchedMethods.get(fn);
    if (!w) {
      w = function () {
        var self = this, args = arguments;
        return batch(function () { return fn.apply(self, args); });
      };
      batchedMethods.set(fn, w);
    }
    return w;
  }

  function isObject(v) {
    return v !== null && (typeof v === "object" || typeof v === "function");
  }

  function reactive(obj) {
    if (!isObject(obj) || typeof obj === "function") return obj;
    if (rawMap.has(obj)) return obj; // already a proxy
    var existing = proxyMap.get(obj);
    if (existing) return existing;
    var p = new Proxy(obj, {
      get: function (t, k, r) {
        if (k === "__isReactive") return true;
        var res = Reflect.get(t, k, r);
        if (typeof k === "symbol") return res;
        if (Array.isArray(t) && typeof res === "function" && ARRAY_MUTATORS[k] === 1 &&
            res === Array.prototype[k]) {
          return batchedMethod(res);
        }
        track(t, k === "length" ? "length" : k);
        return reactive(res);
      },
      set: function (t, k, v, r) {
        var old = t[k];
        var raw = isObject(v) && rawMap.has(v) ? rawMap.get(v) : v;
        var had = Object.prototype.hasOwnProperty.call(t, k);
        var ok = Reflect.set(t, k, raw, r);
        if (Array.isArray(t)) {
          if (!had || old !== raw) trigger(t, ITER);
          trigger(t, k);
        } else if (!had) {
          trigger(t, k);
          trigger(t, ITER);
        } else if (old !== raw) {
          trigger(t, k);
        }
        return ok;
      },
      deleteProperty: function (t, k) {
        var had = Object.prototype.hasOwnProperty.call(t, k);
        var ok = Reflect.deleteProperty(t, k);
        if (had) {
          trigger(t, k);
          trigger(t, ITER);
        }
        return ok;
      },
      // Object.keys / for…in / `k in obj` are tracked, so views over the
      // key set update when keys are added or deleted.
      ownKeys: function (t) {
        track(t, ITER);
        return Reflect.ownKeys(t);
      },
      has: function (t, k) {
        if (typeof k !== "symbol") track(t, k);
        return Reflect.has(t, k);
      },
    });
    proxyMap.set(obj, p);
    rawMap.set(p, obj);
    return p;
  }

  function effect(fn) {
    var e = {
      deps: [],
      active: true,
      run: function () {
        // A disposed effect never runs again: it may already be queued by a
        // trigger that also tore down its region (e.g. {#if user}{{user.name}}
        // after user = null).
        if (!e.active) return;
        cleanup(e);
        var prevE = activeEffect;
        activeEffect = e;
        try {
          return fn();
        } finally {
          activeEffect = prevE;
        }
      },
    };
    if (activeScope) activeScope.push(e);
    e.run();
    return e;
  }

  function cleanup(e) {
    for (var i = 0; i < e.deps.length; i++) e.deps[i].delete(e);
    e.deps.length = 0;
  }

  function runInScope(scope, fn) {
    var prev = activeScope;
    activeScope = scope;
    try {
      return fn();
    } finally {
      activeScope = prev;
    }
  }

  // Disposing an effect also disposes the scopes it owns (onDispose), so a
  // nested {#if}/{#for} dies with the region that contains it.
  function disposeScope(scope) {
    var list = scope.slice();
    scope.length = 0;
    for (var i = 0; i < list.length; i++) {
      var e = list[i];
      e.active = false;
      cleanup(e);
      if (e.onDispose) {
        var d = e.onDispose;
        e.onDispose = null;
        d();
      }
    }
  }

  // ── Formatting ─────────────────────────────────────────────────────────────
  function fmt(v) {
    if (v === null || v === undefined) return "";
    if (typeof v === "object") {
      try {
        return JSON.stringify(v);
      } catch (e) {
        return String(v);
      }
    }
    return String(v);
  }

  // ── DOM helpers ────────────────────────────────────────────────────────────
  function el(tag, setup) {
    var node = document.createElement(tag);
    if (setup) setup(node);
    return node;
  }

  function staticText(s) {
    return document.createTextNode(s);
  }

  function text(getter) {
    var node = document.createTextNode("");
    effect(function () {
      node.data = fmt(getter());
    });
    return node;
  }

  function attr(node, name, getter) {
    effect(function () {
      var v = getter();
      if (v === false || v === null || v === undefined) node.removeAttribute(name);
      else if (v === true) node.setAttribute(name, "");
      else node.setAttribute(name, v);
    });
  }

  function prop(node, name, getter) {
    effect(function () {
      node[name] = getter();
    });
  }

  function cls(node, name, getter) {
    effect(function () {
      node.classList.toggle(name, !!getter());
    });
  }

  function style(node, name, getter) {
    effect(function () {
      node.style.setProperty(name, getter());
    });
  }

  function on(node, ev, handler) {
    node.addEventListener(ev, handler);
  }

  function model(node, get, set) {
    effect(function () {
      var v = fmt(get());
      if (node.type === "checkbox") {
        node.checked = !!get();
      } else if (node.value !== v) {
        node.value = v;
      }
    });
    var evt = node.tagName === "SELECT" ? "change" : "input";
    node.addEventListener(evt, function () {
      set(node.type === "checkbox" ? node.checked : node.value);
    });
  }

  // A fragment returned by region/when/each empties when inserted, but its
  // nodes keep changing; __capyxNodes() lists the nodes it currently owns, so
  // an enclosing region can move or remove all of them (nested {#if}/{#for}).
  function nodesOf(n) {
    if (!n || !n.__capyxNodes) return [n];
    var out = [];
    var list = n.__capyxNodes();
    for (var i = 0; i < list.length; i++) out.push.apply(out, nodesOf(list[i]));
    return out;
  }

  // insert n before ref; returns what to remember for a later detach().
  function placeBefore(n, ref) {
    var parent = ref.parentNode;
    if (n.__capyxNodes) {
      var ns = nodesOf(n);
      for (var i = 0; i < ns.length; i++) parent.insertBefore(ns[i], ref);
      return n;
    }
    if (n.nodeType === 11 || n.kind === "fragment") {
      // a plain fragment: remember its children before they move
      var kids = Array.prototype.slice.call(n.childNodes);
      parent.insertBefore(n, ref);
      var holder = { __capyxNodes: function () { return kids; } };
      return holder;
    }
    parent.insertBefore(n, ref);
    return n;
  }

  function detach(n) {
    var ns = nodesOf(n);
    for (var i = 0; i < ns.length; i++) {
      if (ns[i] && ns[i].parentNode) ns[i].parentNode.removeChild(ns[i]);
    }
  }

  // anchored dynamic region: render() returns Node | Node[] | null and is
  // re-run when its tracked deps change. Inner bindings own their own effects.
  // onDispose (optional) runs when the region itself is disposed.
  function region(render, onDispose) {
    var frag = document.createDocumentFragment();
    var end = document.createComment("");
    frag.appendChild(end);
    var current = [];
    var scope = [];
    var e = effect(function () {
      // a fresh scope per render; the previous render's inner effects die
      var prev = scope;
      scope = [];
      disposeScope(prev);
      var produced = runInScope(scope, render);
      for (var i = 0; i < current.length; i++) detach(current[i]);
      current = [];
      if (produced) {
        var nodes = Array.isArray(produced) ? produced : [produced];
        for (var k = 0; k < nodes.length; k++) {
          if (nodes[k]) current.push(placeBefore(nodes[k], end));
        }
      }
    });
    e.onDispose = function () {
      disposeScope(scope);
      if (onDispose) onDispose();
    };
    frag.__capyxNodes = function () { return current.concat([end]); };
    return frag;
  }

  // when: branchKey() is the only tracked read; the chosen builder runs without
  // re-running on inner changes (its bindings own their effects).
  function when(branchKey, builders) {
    var lastKey;
    var lastScope = [];
    return region(function () {
      var key = branchKey();
      if (key === lastKey && lastScope.__node) return lastScope.__node;
      disposeScope(lastScope);
      lastScope = [];
      lastKey = key;
      var build = builders[key];
      var node = build ? runInScope(lastScope, build) : null;
      lastScope.__node = node;
      return node;
    }, function () {
      disposeScope(lastScope);
      lastScope = [];
      lastKey = undefined;
    });
  }

  // Does builder(item, index) read its index parameter? Compiled loops name it
  // `$i`. Rows of a builder that never reads it are kept when they move.
  function readsIndex(builder) {
    if (builder.length < 2) return false;
    try {
      var src = Function.prototype.toString.call(builder);
      var open = src.indexOf("("), close = src.indexOf(")");
      if (open < 0 || close < open) return true;
      var name = (src.slice(open + 1, close).split(",")[1] || "").replace(/=.*$/, "").trim();
      if (!name) return false;
      var esc = name.replace(/[$]/g, "\\$");
      return new RegExp("(^|[^\\w$])" + esc + "(?![\\w$])").test(src.slice(close + 1));
    } catch (err) {
      return true;
    }
  }

  // each: keyed list. The control effect tracks only the list structure; each
  // item's bindings track that item's fields, so mutating one item updates only
  // its own nodes. Repeated keys (e.g. duplicate primitive values) get one row
  // per occurrence. A row whose builder reads its index ($i) is rebuilt when
  // its position changes, so $i is always the row's current index.
  function each(getList, keyOf, builder, emptyBuilder) {
    var frag = document.createDocumentFragment();
    var end = document.createComment("");
    frag.appendChild(end);
    var cache = new Map(); // row key -> {node, scope, idx}
    var occTokens = new Map(); // key -> [token for 2nd, 3rd, … occurrence]
    var emptyEntry = null;
    var order = []; // entries in display order, for __capyxNodes
    var usesIndex = readsIndex(builder);

    function rowKey(key, n) {
      if (n === 0) return key;
      var arr = occTokens.get(key);
      if (!arr) {
        arr = [];
        occTokens.set(key, arr);
      }
      if (!arr[n]) arr[n] = { key: key, occurrence: n };
      return arr[n];
    }

    function drop(entry) {
      if (entry.node) detach(entry.node);
      disposeScope(entry.scope);
    }

    var e = effect(function () {
      var list = getList() || [];
      var len = list.length;
      var seen = new Set();
      var counts = new Map();
      order = [];
      // Insert in order (insertBefore on an existing node moves it).
      for (var i = 0; i < len; i++) {
        var item = list[i];
        var base = keyOf ? keyOf(item, i) : i;
        var n = counts.get(base) || 0;
        counts.set(base, n + 1);
        var key = rowKey(base, n);
        seen.add(key);
        var entry = cache.get(key);
        if (entry && usesIndex && entry.idx !== i) {
          drop(entry);
          entry = null;
        }
        if (!entry) {
          var scope = [];
          var node = runInScope(scope, (function (it, idx) {
            return function () { return builder(it, idx); };
          })(item, i));
          entry = { node: node, scope: scope, idx: i };
          cache.set(key, entry);
        }
        entry.idx = i;
        if (entry.node) entry.node = placeBefore(entry.node, end);
        order.push(entry);
      }
      cache.forEach(function (entry, key) {
        if (!seen.has(key)) {
          drop(entry);
          cache.delete(key);
        }
      });
      occTokens.forEach(function (arr, key) {
        var n = counts.get(key) || 0;
        if (n <= 1) occTokens.delete(key);
        else arr.length = n;
      });
      if (len === 0 && emptyBuilder) {
        if (!emptyEntry) {
          var es = [];
          emptyEntry = { node: runInScope(es, emptyBuilder), scope: es };
        }
        if (emptyEntry.node) emptyEntry.node = placeBefore(emptyEntry.node, end);
      } else if (emptyEntry) {
        drop(emptyEntry);
        emptyEntry = null;
      }
    });
    e.onDispose = function () {
      cache.forEach(function (entry) { disposeScope(entry.scope); });
      cache.clear();
      if (emptyEntry) disposeScope(emptyEntry.scope);
      emptyEntry = null;
    };
    frag.__capyxNodes = function () {
      var out = [];
      for (var i = 0; i < order.length; i++) if (order[i].node) out.push(order[i].node);
      if (emptyEntry && emptyEntry.node) out.push(emptyEntry.node);
      out.push(end);
      return out;
    };
    return frag;
  }

  // ── App bootstrap ──────────────────────────────────────────────────────────
  function mount(root, viewFn) {
    var node = viewFn();
    root.appendChild(node);
    return node;
  }

  function makeHandler(spec) {
    // spec: { state: {...}, methods: {name: fn}, ports: {...} }
    var base = {};
    var k;
    for (k in spec.state) base[k] = spec.state[k];
    for (k in spec.methods) {
      Object.defineProperty(base, k, {
        value: spec.methods[k],
        enumerable: false,
        writable: true,
      });
    }
    if (spec.ports) {
      // configurable so the reactive proxy's get trap may return a wrapped
      // value without violating the non-configurable/non-writable invariant.
      Object.defineProperty(base, "$ports", {
        value: spec.ports,
        enumerable: false,
        configurable: true,
        writable: true,
      });
    }
    var self = reactive(base);
    if (typeof base.mount === "function") {
      try {
        base.mount.call(self);
      } catch (e) {
        console.error("handler mount failed:", e);
      }
    }
    return self;
  }

  global.CAPYX = {
    reactive: reactive,
    effect: effect,
    batch: batch,
    el: el,
    text: text,
    staticText: staticText,
    attr: attr,
    prop: prop,
    cls: cls,
    style: style,
    on: on,
    model: model,
    when: when,
    each: each,
    region: region,
    mount: mount,
    makeHandler: makeHandler,
    fmt: fmt,
  };
})(typeof window !== "undefined" ? window : globalThis);
