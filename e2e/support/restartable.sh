# Code generated from BOOK.org by make tangle. DO NOT EDIT.

# restartable.sh builds once and starts a new server process after each exit.
# Each process draws a new signing secret, so POST /restart tests a real restart.
set -e
dir="$(mktemp -d)"
trap 'kill "$pid" 2>/dev/null; rm -rf "$dir"; exit 0' TERM INT
go build -o "$dir/support" ./support
while :; do
	"$dir/support" -addr 127.0.0.1:4006 -restartable &
	pid=$!
	wait "$pid" || true
done
