// jsc_prelude.js — loaded first by the JavaScriptCore (osascript) JS tests.
// Gives every test file the same tiny reporter: each check prints
// "PASS <name>" or "FAIL <name>: <why>"; the Go side fails on any FAIL line and
// requires the final "DONE" sentinel.
// osascript's JavaScriptCore has no timers. setTimeout runs as a microtask;
// intervals are registered but never fire on their own (a test that needs
// ticks drives them explicitly); clear* cancels either.
if (typeof setTimeout === "undefined") {
  (function () {
    var nextId = 1, live = {};
    globalThis.setTimeout = function (fn) {
      var id = nextId++; live[id] = true;
      Promise.resolve().then(function () { if (live[id]) { delete live[id]; fn(); } });
      return id;
    };
    globalThis.setInterval = function () { var id = nextId++; live[id] = true; return id; };
    globalThis.clearTimeout = globalThis.clearInterval = function (id) { delete live[id]; };
  })();
}
var __results = [];
function check(name, fn) {
  try {
    var r = fn();
    if (r === false) __results.push("FAIL " + name + ": returned false");
    else __results.push("PASS " + name);
  } catch (e) {
    __results.push("FAIL " + name + ": " + (e && e.message ? e.message : e));
  }
}
// checkAsync(name, fn): fn returns a promise. Async checks run one after
// another, after every sync check, when finish() is called.
var __asyncChecks = [];
function checkAsync(name, fn) { __asyncChecks.push({ name: name, fn: fn }); }
function __runAsync(i) {
  if (i >= __asyncChecks.length) return Promise.resolve();
  var c = __asyncChecks[i];
  var p;
  try {
    p = Promise.resolve(c.fn());
  } catch (e) {
    p = Promise.reject(e);
  }
  return p.then(function (r) {
    if (r === false) __results.push("FAIL " + c.name + ": returned false");
    else __results.push("PASS " + c.name);
  }, function (e) {
    __results.push("FAIL " + c.name + ": " + (e && e.message ? e.message : e));
  }).then(function () { return __runAsync(i + 1); });
}
function eq(got, want, what) {
  if (got !== want) throw new Error((what || "value") + " = " + JSON.stringify(got) + ", want " + JSON.stringify(want));
}
function finish() {
  return __runAsync(0).then(function () {
    console.log(__results.join("\n") + "\nDONE");
  });
}
