// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package live

import "fmt"

// layout is the document the client boots from.
func layout(container string) string {
	return fmt.Sprintf(`
<!doctype html>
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
</html>
`, container)
}
