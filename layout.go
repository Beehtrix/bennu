// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package bennu

import (
	"encoding/json"
	"fmt"
	"html"
)

// layout is the document the client boots from. It loads the client
// bundles from assetsPath and connects the client to socketPath.
func layout(container, assetsPath, socketPath string) string {
	// json.Marshal escapes <, > and &, so the path cannot end the script.
	// A string always marshals.
	socket, _ := json.Marshal(socketPath)
	assets := html.EscapeString(assetsPath)
	return fmt.Sprintf(`<!doctype html>
<html>
<head>
<meta charset="utf-8">
<script src="%s/phoenix.min.js"></script>
<script src="%s/phoenix_live_view.min.js"></script>
</head>
<body>
%s
<script>
  window.liveSocket = new LiveView.LiveSocket(%s, Phoenix.Socket, {params: {}});
  window.liveSocket.connect();
</script>
</body>
</html>`, assets, assets, container, socket)
}
