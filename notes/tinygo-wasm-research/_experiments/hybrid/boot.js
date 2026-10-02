// Loads the wasm module and gives Phoenix.Socket a transport that sends the
// frames of wasm views to the module and every other frame to the server.
(() => {
  const isWasmTopic = (topic) => topic.startsWith("lv:wasm-");
  const go = new Go();
  const ready = fetch("/wasm/counter.wasm")
    .then((response) => response.arrayBuffer())
    .then((bytes) => WebAssembly.instantiate(bytes, go.importObject))
    .then(({ instance }) => {
      go.run(instance);
    });

  // log appends a frame and its route to the page's frame log.
  const log = (route, text) => {
    const el = document.getElementById("frame-log");
    if (el) {
      el.textContent += `${route} ${text}\n`;
    }
  };

  // RoutingTransport is a WebSocket that answers the frames of wasm views in the page.
  class RoutingTransport {
    constructor(url) {
      this.onopen = () => {};
      this.onerror = () => {};
      this.onclose = () => {};
      this.onmessage = () => {};
      this.ws = new WebSocket(url);
      this.ws.onopen = (e) => this.onopen(e);
      this.ws.onerror = (e) => this.onerror(e);
      this.ws.onclose = (e) => this.onclose(e);
      this.ws.onmessage = (e) => {
        log("server ->", e.data);
        this.onmessage(e);
      };
    }

    get readyState() {
      return this.ws.readyState;
    }

    get bufferedAmount() {
      return this.ws.bufferedAmount;
    }

    get binaryType() {
      return this.ws.binaryType;
    }

    set binaryType(type) {
      this.ws.binaryType = type;
    }

    close(code, reason) {
      this.ws.close(code, reason);
    }

    // send passes a frame of a wasm view to the module, and any other frame to the server.
    send(data) {
      const topic = typeof data === "string" ? JSON.parse(data)[2] : "";
      if (!isWasmTopic(topic)) {
        log("-> server", data);
        this.ws.send(data);
        return;
      }
      log("-> wasm", data);
      ready
        .then(() => {
          const out = globalThis.liveTemplHandle(data);
          if (out.startsWith("error: ")) {
            log("wasm error", out);
            return;
          }
          for (const reply of JSON.parse(out) ?? []) {
            const text = JSON.stringify(reply);
            log("wasm ->", text);
            this.onmessage({ data: text });
          }
        })
        .catch((err) => log("wasm error", String(err)));
    }
  }

  // RoutingSocket is a Phoenix.Socket with the routing transport. The layout
  // creates the LiveSocket with Phoenix.Socket, and the bundle's exports are
  // read-only, so a new Phoenix object replaces the old one.
  class RoutingSocket extends Phoenix.Socket {
    constructor(endPoint, opts = {}) {
      super(endPoint, { ...opts, transport: RoutingTransport });
    }
  }
  window.Phoenix = { ...window.Phoenix, Socket: RoutingSocket };
})();
