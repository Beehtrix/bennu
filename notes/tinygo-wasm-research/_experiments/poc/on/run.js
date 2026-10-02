// Runs the live.On probe.
// Usage: node run.js WASM_EXEC_JS MODULE_WASM
const fs = require("fs");
require(process.argv[2]);
const go = new Go();
WebAssembly.instantiate(fs.readFileSync(process.argv[3]), go.importObject).then(({ instance }) => go.run(instance));
