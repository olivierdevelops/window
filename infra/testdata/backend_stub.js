// backend_stub.js — the page environment assets/backend.js expects, for the
// JavaScriptCore tests: window events, logFromJS and a replaceable
// __CALL_BACKEND. Loaded after jsc_prelude.js and before backend.js.
var __listeners = {};
globalThis.window = globalThis;
window.addEventListener = function (name, fn) { (__listeners[name] = __listeners[name] || []).push(fn); };
window.removeEventListener = function (name, fn) {
  var ls = __listeners[name] || [];
  var i = ls.indexOf(fn);
  if (i >= 0) ls.splice(i, 1);
};
// fire(name, detail): what Go's SendEvent does (a CustomEvent with detail).
function fire(name, detail) {
  var ls = (__listeners[name] || []).slice();
  for (var i = 0; i < ls.length; i++) ls[i]({ type: name, detail: detail });
}
function listenerCount(name) { return (__listeners[name] || []).length; }

var __logs = [];
function logFromJS(level, msg) { __logs.push(level + ":" + msg); }

var __origLogCalls = 0;
var __origLog = console.log;
console.log = function () { __origLogCalls++; return __origLog.apply(console, arguments); };

// Tests replace this per case.
var __CALL_BACKEND = function () { return Promise.resolve({ result: null }); };
