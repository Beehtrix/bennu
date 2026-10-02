// Sends Phoenix frames to the wasm counter, in a Phoenix client's order.
// Usage: node run.js WASM_EXEC_JS MODULE_WASM
const fs = require("fs");
require(process.argv[2]);
const go = new Go();
WebAssembly.instantiate(fs.readFileSync(process.argv[3]), go.importObject).then(({ instance }) => {
  go.run(instance);
  const send = (frame) => {
    const start = performance.now();
    const out = globalThis.liveTemplHandle(JSON.stringify(frame));
    const took = (performance.now() - start).toFixed(2);
    console.log(`${frame[3]} ${frame[4].event ?? ""} (${took} ms): ${out}`);
  };
  send(["1", "1", "lv:phx-counter", "phx_join", { url: "http://localhost/counter", params: {}, session: "", static: "" }]);
  send(["1", "2", "lv:phx-counter", "event", { type: "click", event: "counter:Inc", value: {} }]);
  send(["1", "3", "lv:phx-counter", "event", { type: "click", event: "counter:Inc", value: {} }]);
  send(["1", "4", "lv:phx-counter", "event", { type: "click", event: "counter:Dec", value: {} }]);
  console.log(`html: ${globalThis.liveTemplHTML()}`);
  process.exit(0);
});
