// Runs the counter's wasm module and patches the page from its wire frames.
const topic = "lv:phx-wasm-counter";
const root = document.getElementById("counter-root");
const statusLine = document.getElementById("status");
const frameLog = document.getElementById("frame-log");
let ref = 0;
let rendered = null;

// isTree tells a nested tree from a string slot.
const isTree = (v) => typeof v === "object" && v !== null && !Array.isArray(v);

// toHTML joins a tree's statics and slots into markup.
function toHTML(tree) {
  if (!Array.isArray(tree.s)) {
    throw new Error('this page does not render shared statics ("s" as a number)');
  }
  if ("k" in tree) {
    throw new Error('this page does not render lists ("k")');
  }
  let html = tree.s[0];
  for (let i = 1; i < tree.s.length; i++) {
    const slot = tree[i - 1];
    html += (isTree(slot) ? toHTML(slot) : slot) + tree.s[i];
  }
  return html;
}

// merge writes a diff into a tree. A nested diff with statics replaces its tree.
function merge(tree, diff) {
  for (const [key, value] of Object.entries(diff)) {
    if (isTree(value) && !("s" in value) && isTree(tree[key])) {
      merge(tree[key], value);
    } else {
      tree[key] = value;
    }
  }
}

// show appends a frame to the frame log.
function show(direction, frame) {
  frameLog.textContent += `${direction} ${JSON.stringify(frame)}\n`;
}

// apply takes the rendered tree or the diff of a reply into the page.
function apply(reply) {
  const [, , , event, payload] = reply;
  if (event === "phx_error") {
    statusLine.textContent = "The live page crashed.";
    return;
  }
  const response = payload.response ?? {};
  if (response.rendered) {
    rendered = response.rendered;
  } else if (response.diff) {
    merge(rendered, response.diff);
  } else {
    return;
  }
  root.innerHTML = toHTML(rendered);
}

// send passes a frame to the module and applies its replies.
function send(event, payload) {
  ref += 1;
  const frame = ["1", String(ref), topic, event, payload];
  show("->", frame);
  const out = globalThis.liveTemplHandle(JSON.stringify(frame));
  if (out.startsWith("error: ")) {
    statusLine.textContent = out;
    return;
  }
  for (const reply of JSON.parse(out) ?? []) {
    show("<-", reply);
    apply(reply);
  }
}

// A click on an element with phx-click becomes an event frame.
root.addEventListener("click", (e) => {
  const el = e.target.closest("[phx-click]");
  if (!el || !root.contains(el)) {
    return;
  }
  const value = {};
  for (const attr of el.attributes) {
    if (attr.name.startsWith("phx-value-")) {
      value[attr.name.slice("phx-value-".length)] = attr.value;
    }
  }
  send("event", { type: "click", event: el.getAttribute("phx-click"), value });
});

const go = new Go();
const start = performance.now();
fetch("counter.wasm")
  .then((response) => response.arrayBuffer())
  .then((bytes) => WebAssembly.instantiate(bytes, go.importObject))
  .then(({ instance }) => {
    go.run(instance);
    send("phx_join", { url: location.href, params: {}, session: "", static: "" });
    statusLine.textContent = `Loaded counter.wasm and joined in ${Math.round(performance.now() - start)} ms.`;
  })
  .catch((err) => {
    statusLine.textContent = `Error: ${err}`;
  });
