// backend_test.js — JavaScriptCore tests for assets/backend.js
// (PROP-2026-0003 F24–F28). Loaded after jsc_prelude.js, backend_stub.js and
// backend.js. Replies are delivered the way Go does it: a window event named
// by the event id, whose detail is the whole reply envelope.

checkAsync("F25 the page picks the event id and listens before calling", function () {
  var seenId = null;
  var replies = [];
  __CALL_BACKEND = function (name, params, eventId) {
    seenId = eventId;
    // the fastest backend: replies before the binding has even returned
    fire(eventId, { id: "r1", function: name, data: { v: params.v + 1 }, done: true, type: "data" });
    return Promise.resolve({ eventId: eventId });
  };
  return BACKEND.call("add", { v: 5 }, function (r, err) { replies.push([r, err]); }).then(function () {
    eq(typeof seenId, "string", "eventId type");
    eq(seenId.indexOf("backend:result:"), 0, "eventId prefix");
    eq(replies.length, 1, "replies");
    eq(replies[0][0].data.v, 6, "data");
  });
});

checkAsync("F25 two calls get distinct event ids", function () {
  var ids = [];
  __CALL_BACKEND = function (n, p, id) { ids.push(id); fire(id, { data: 1, done: true }); return Promise.resolve({ eventId: id }); };
  return Promise.all([BACKEND.call("a", {}), BACKEND.call("b", {})]).then(function () {
    eq(ids.length, 2);
    eq(ids[0] !== ids[1], true, "distinct");
  });
});

checkAsync("F24 a reply with type eval runs its code and is not passed as data", function () {
  globalThis.__evaled = 0;
  var replies = [];
  __CALL_BACKEND = function (n, p, id) {
    Promise.resolve().then(function () {
      fire(id, { type: "eval", code: "globalThis.__evaled = 42", data: {}, done: false });
      fire(id, { type: "data", data: { ok: true }, done: true });
    });
    return Promise.resolve({ eventId: id });
  };
  return BACKEND.call("x", {}, function (r) { replies.push(r); }).then(function () {
    eq(globalThis.__evaled, 42, "eval ran");
    eq(replies.length, 1, "data replies");
    eq(replies[0].data.ok, true, "data");
  });
});

checkAsync("F26 the promise rejects when __CALL_BACKEND throws", function () {
  var cb = [];
  __CALL_BACKEND = function () { throw new Error("boom"); };
  return BACKEND.call("x", {}, function (r, err) { cb.push([r, err]); }).then(function () {
    throw new Error("resolved, want reject");
  }, function (e) {
    eq(String(e && e.message), "boom", "rejection");
    eq(cb.length, 1, "onReply calls");
    eq(cb[0][0], null, "onReply data");
  });
});

checkAsync("F26 the promise rejects when __CALL_BACKEND rejects", function () {
  var cb = 0;
  __CALL_BACKEND = function () { return Promise.reject(new Error("nope")); };
  return BACKEND.call("x", {}, function () { cb++; }).then(function () {
    throw new Error("resolved, want reject");
  }, function (e) {
    eq(String(e && e.message), "nope");
    eq(cb, 1, "onReply calls");
  });
});

checkAsync("F27 the listener is removed after done; errors are passed", function () {
  var id;
  var got = [];
  __CALL_BACKEND = function (n, p, eventId) {
    id = eventId;
    Promise.resolve().then(function () {
      fire(id, { data: { error: "bad input" }, done: false });
      fire(id, { data: null, err: "transport", done: true });
      fire(id, { data: "late", done: true }); // after done: ignored
    });
    return Promise.resolve({ eventId: eventId });
  };
  return BACKEND.call("x", {}, function (r) { got.push(r); }).then(function () {
    eq(listenerCount(id), 0, "listeners left");
    eq(got.length, 2, "replies");
    eq(got[0].err, "bad input", "data.error");
    eq(got[1].err, "transport", "detail.err");
  });
});

checkAsync("in-process {result} resolves with data and removes the listener", function () {
  var id, got;
  __CALL_BACKEND = function (n, p, eventId) { id = eventId; return Promise.resolve({ result: { sum: 3 } }); };
  return BACKEND.call("sum", {}, function (r) { got = r; }).then(function () {
    eq(got.data.sum, 3);
    eq(listenerCount(id), 0, "listeners left");
  });
});

checkAsync("{err} answer reaches onReply and settles", function () {
  var got;
  __CALL_BACKEND = function () { return Promise.resolve({ err: "unknown function" }); };
  return BACKEND.call("nope", {}, function (r, err) { got = [r, err]; }).then(function () {
    eq(got[0], null);
    eq(got[1], "unknown function");
  });
});

check("F28 console wrapper survives circular objects and BigInt", function () {
  var before = __origLogCalls;
  var o = { a: 1 };
  o.self = o;
  console.log("x", o);
  if (typeof BigInt === "function") console.log(BigInt(10));
  console.log(undefined, function f() {});
  eq(__origLogCalls - before, typeof BigInt === "function" ? 3 : 2, "original console calls");
  eq(__logs.length >= 2, true, "forwarded to logFromJS");
});

finish();
