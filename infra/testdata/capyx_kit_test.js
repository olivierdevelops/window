// capyx_kit_test.js — JavaScriptCore tests for the compiled-app path: the
// harness of testdata/capyx_kit_test.capyx driven through CAPYX_TEST_KIT
// (F30–F32 end to end, F37) and the Test Bench (F36). Loaded after
// jsc_prelude.js, the DOM shim, the runtime, the harness and the kit.
if (typeof setTimeout === "undefined") {
  globalThis.setTimeout = function (fn) { Promise.resolve().then(fn); return 0; };
}
var K = CAPYX_TEST_KIT;

function stepsOK(res) {
  if (!res.ok) {
    var bad = res.steps.filter(function (s) { return !s.ok; }).map(function (s) { return s.op + ": " + s.message; });
    throw new Error((res.error || "") + " " + bad.join("; "));
  }
  return true;
}

check("F37 input on <select> updates bound state", function () {
  return stepsOK(K.runScenario({ name: "select", steps: [
    { op: "mount", component: "kit" },
    { op: "input", selector: "select", value: "CA" },
    { op: "expectState", field: "country", value: "CA" },
    { op: "expectText", value: "country=CA" },
  ] }));
});

checkAsync("F37 async call steps are awaited before the next step", function () {
  var res = K.runScenario({ name: "async", steps: [
    { op: "mock", cap: "Store", method: "fetch", returns: function () { return Promise.resolve("mocked"); } },
    { op: "mount", component: "kit" },
    { op: "call", method: "load" },
    { op: "expectState", field: "loaded", value: "mocked" },
    { op: "expectText", value: "loaded=mocked" },
  ] });
  if (!res || typeof res.then !== "function") throw new Error("runScenario did not return a promise for an async call");
  eq(JSON.stringify(res).indexOf("await runScenario") >= 0, true, "un-awaited promise encodes as a failure");
  return res.then(stepsOK);
});

checkAsync("F37 runSuite awaits async scenarios", function () {
  var out = K.runSuite({ name: "s", scenarios: [
    { name: "sync", steps: [{ op: "mount", component: "kit" }, { op: "expectText", value: "country=US" }] },
    { name: "async", steps: [
      { op: "mock", cap: "Store", method: "fetch", returns: function () { return Promise.resolve("x"); } },
      { op: "mount", component: "kit" },
      { op: "call", method: "load" },
      { op: "expectState", field: "loaded", value: "x" },
    ] },
  ] });
  return Promise.resolve(out).then(function (o) {
    eq(o.passed, 2, "passed");
    eq(o.failed, 0, "failed");
  });
});

check("F30 compiled {#if user}{{ user.name }}{/if} survives user = null", function () {
  return stepsOK(K.runScenario({ name: "logout", steps: [
    { op: "mount", component: "kit" },
    { op: "expectText", value: "ann" },
    { op: "click", text: "logout" },
    { op: "expectState", field: "user", value: null },
    { op: "expectCount", selector: ".user", count: 0 },
  ] }));
});

check("F31/F32 compiled list: duplicates, pop, remove($i)", function () {
  return stepsOK(K.runScenario({ name: "list", steps: [
    { op: "mount", component: "kit" },
    { op: "expectCount", selector: "li", count: 3 },
    { op: "expectText", value: "0:ax1:ax2:bx" },
    { op: "click", text: "pop" },
    { op: "expectState", field: "tags", value: ["a", "a"] },
    { op: "expectCount", selector: "li", count: 2 },
    { op: "set", field: "tags", value: ["p", "q", "r"] },
    { op: "click", selector: ".rm" },
    { op: "expectState", field: "tags", value: ["q", "r"] },
    { op: "expectText", value: "0:qx1:rx" },
  ] }));
});

check("F32 remove($i) after an earlier removal removes the clicked row", function () {
  K.runScenario({ name: "m", steps: [{ op: "mount", component: "kit" }] });
  var h = K.current().handler;
  h.tags = ["p", "q", "r"];
  h.tags.splice(0, 1); // rows now q, r
  var rms = K.findAll({ selector: ".rm" });
  rms[1].dispatch("click"); // the "r" row
  eq(JSON.stringify(h.tags), '["q"]', "tags");
});

check("F36 Test Bench records one step per click after remounts", function () {
  var B = CAPYX_BENCH;
  var root = globalThis.__APP_ROOT__;
  var comp = root.querySelector(".cb-comp");
  comp.dispatch("click"); // select → remount
  comp.dispatch("click"); // and again
  var preview = root.querySelector(".cb-preview");
  var before = B.state.steps.length;
  var btn = preview.querySelector(".logout");
  if (!btn) throw new Error("no logout button in preview");
  btn.dispatch("click");
  eq(B.state.steps.length - before, 1, "steps recorded for one click");
});

finish();
