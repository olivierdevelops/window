// dom_shim.js — a minimal DOM used to execute compiled .capyx apps under Node
// in tests (no browser). Implements just enough of the DOM for the capyx
// runtime: element/text/comment/fragment nodes, insertBefore/appendChild/
// removeChild, attributes, classList, style, and event dispatch (bubbling,
// preventDefault, stopPropagation).
(function (g) {
  function Node(kind) {
    this.kind = kind;
    this.childNodes = [];
    this.parentNode = null;
    this.listeners = {};
    this.attributes = {};
    this._classes = new Set();
    this.style = {
      _p: {},
      setProperty: function (k, v) { this._p[k] = v; },
    };
    this.data = "";
    this.value = "";
    this.checked = false;
    this.type = "";
  }
  Object.defineProperty(Node.prototype, "className", {
    get: function () { return Array.from(this._classes).join(" "); },
    set: function (s) {
      this._classes = new Set(String(s).split(/\s+/).filter(Boolean));
      this.attributes["class"] = String(s);
    },
  });
  // classList changes are reflected in the class attribute, as in the DOM
  // (an element that never had a class attribute keeps none while empty).
  function syncClassAttr(n) {
    if (!Object.prototype.hasOwnProperty.call(n.attributes, "class") && n._classes.size === 0) return;
    n.attributes["class"] = Array.from(n._classes).join(" ");
  }
  Object.defineProperty(Node.prototype, "classList", {
    get: function () {
      var self = this;
      return {
        add: function () {
          for (var i = 0; i < arguments.length; i++) self._classes.add(arguments[i]);
          syncClassAttr(self);
        },
        remove: function () {
          for (var i = 0; i < arguments.length; i++) self._classes.delete(arguments[i]);
          syncClassAttr(self);
        },
        contains: function (c) { return self._classes.has(c); },
        toggle: function (c, force) {
          var has = self._classes.has(c);
          var want = force === undefined ? !has : !!force;
          if (want) self._classes.add(c); else self._classes.delete(c);
          if (want !== has) syncClassAttr(self);
          return want;
        },
      };
    },
  });
  Object.defineProperty(Node.prototype, "tagName", {
    get: function () { return (this._tag || "").toUpperCase(); },
  });
  Object.defineProperty(Node.prototype, "textContent", {
    get: function () {
      if (this.kind === "text") return this.data;
      var out = "";
      for (var i = 0; i < this.childNodes.length; i++) out += this.childNodes[i].textContent;
      return out;
    },
  });
  Node.prototype.setAttribute = function (k, v) { this.attributes[k] = String(v); if (k === "class") this.className = v; };
  Node.prototype.removeAttribute = function (k) {
    delete this.attributes[k];
    if (k === "class") this._classes = new Set();
  };
  Node.prototype.getAttribute = function (k) {
    return Object.prototype.hasOwnProperty.call(this.attributes, k) ? this.attributes[k] : null;
  };
  Node.prototype.hasAttribute = function (k) { return Object.prototype.hasOwnProperty.call(this.attributes, k); };
  Node.prototype.addEventListener = function (ev, fn) {
    var ls = (this.listeners[ev] = this.listeners[ev] || []);
    if (ls.indexOf(fn) < 0) ls.push(fn); // the DOM ignores duplicate registrations
  };
  Node.prototype.removeEventListener = function (ev, fn) {
    var ls = this.listeners[ev];
    if (!ls) return;
    var i = ls.indexOf(fn);
    if (i >= 0) ls.splice(i, 1);
  };

  // Event: the subset of the DOM Event interface the runtime and tests use.
  function Event(type, init) {
    init = init || {};
    this.type = type;
    this.bubbles = !!init.bubbles;
    this.cancelable = !!init.cancelable;
    this.detail = init.detail;
    this.target = null;
    this.currentTarget = null;
    this.defaultPrevented = false;
    this._stop = false;
    this._stopNow = false;
  }
  Event.prototype.preventDefault = function () { if (this.cancelable) this.defaultPrevented = true; };
  Event.prototype.stopPropagation = function () { this._stop = true; };
  Event.prototype.stopImmediatePropagation = function () { this._stop = true; this._stopNow = true; };

  // dispatchEvent: target phase, then bubbling through the ancestors when the
  // event bubbles. Returns false when a listener called preventDefault().
  Node.prototype.dispatchEvent = function (evt) {
    if (!(evt instanceof Event)) {
      // a host Event (e.g. Node's own): its target is read-only, so dispatch
      // a shim copy and report preventDefault back.
      var orig = evt;
      evt = new Event(orig.type, { bubbles: orig.bubbles, cancelable: orig.cancelable, detail: orig.detail });
      var res = this.dispatchEvent(evt);
      if (!res && typeof orig.preventDefault === "function") orig.preventDefault();
      return res;
    }
    evt.target = this;
    var n = this;
    while (n) {
      var ls = (n.listeners[evt.type] || []).slice();
      evt.currentTarget = n;
      for (var i = 0; i < ls.length; i++) {
        ls[i].call(n, evt);
        if (evt._stopNow) break;
      }
      if (evt._stop || !evt.bubbles) break;
      n = n.parentNode;
    }
    evt.currentTarget = null;
    return !evt.defaultPrevented;
  };
  // dispatch(name): fire a bubbling, cancelable event as a user action would.
  Node.prototype.dispatch = function (ev) {
    var evt = new Event(ev, { bubbles: true, cancelable: true });
    this.dispatchEvent(evt);
    return evt;
  };
  Node.prototype.insertBefore = function (node, ref) {
    if (node.kind === "fragment") {
      var kids = node.childNodes.slice();
      node.childNodes = [];
      for (var i = 0; i < kids.length; i++) {
        kids[i].parentNode = null;
        this.insertBefore(kids[i], ref);
      }
      return node;
    }
    if (node.parentNode) node.parentNode.removeChild(node);
    if (ref == null) {
      this.childNodes.push(node);
    } else {
      var idx = this.childNodes.indexOf(ref);
      if (idx < 0) this.childNodes.push(node);
      else this.childNodes.splice(idx, 0, node);
    }
    node.parentNode = this;
    return node;
  };
  Node.prototype.appendChild = function (node) { return this.insertBefore(node, null); };
  Node.prototype.removeChild = function (node) {
    var idx = this.childNodes.indexOf(node);
    if (idx >= 0) this.childNodes.splice(idx, 1);
    node.parentNode = null;
    return node;
  };
  Node.prototype.remove = function () { if (this.parentNode) this.parentNode.removeChild(this); };
  // Descendants only, as in the DOM: the element itself never matches.
  Node.prototype.querySelectorAll = function (sel) {
    var out = [];
    var self = this;
    walk(this, function (n) {
      if (n === self || n.kind !== "element") return;
      if (sel === "*") { out.push(n); return; }
      if (sel[0] === ".") { if (n._classes.has(sel.slice(1))) out.push(n); return; }
      if (n._tag === sel.toLowerCase()) out.push(n);
    });
    return out;
  };
  Node.prototype.querySelector = function (sel) { return this.querySelectorAll(sel)[0] || null; };

  function walk(node, fn) {
    fn(node);
    for (var i = 0; i < node.childNodes.length; i++) walk(node.childNodes[i], fn);
  }

  function mkEl(tag) { var n = new Node("element"); n._tag = tag; return n; }

  var root = mkEl("div");
  root.attributes.id = "app";

  g.document = {
    readyState: "complete",
    createElement: function (tag) { return mkEl(tag); },
    createTextNode: function (s) { var n = new Node("text"); n.data = String(s); return n; },
    createComment: function (s) { var n = new Node("comment"); n.data = String(s); return n; },
    createDocumentFragment: function () { return new Node("fragment"); },
    getElementById: function (id) { return id === "app" ? root : null; },
    addEventListener: function () {},
    body: root,
  };
  if (typeof g.Event !== "function") g.Event = Event;
  g.window = g;
  g.__APP_ROOT__ = root;
  g.__walk__ = walk;
})(globalThis);
