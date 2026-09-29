// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package live

import "fmt"

// layout returns the document the client boots from, with the overlay in
// development mode.
func layout(container string, development bool) string {
	// HOLE(3): in development mode, load /assets/live-templ-dev.js and attach it before the LiveSocket connects
	return fmt.Sprintf(`<!doctype html>
<html>
<head>
<meta charset="utf-8">
<script src="/assets/phoenix.min.js"></script>
<script src="/assets/phoenix_live_view.min.js"></script>
</head>
<body>
%s
<script>
  window.liveSocket = new LiveView.LiveSocket("/live", Phoenix.Socket, {params: {}});
  window.liveSocket.connect();
</script>
</body>
</html>`, container)
}
