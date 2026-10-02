#!/bin/sh
# Runs the tests of each package with TinyGo: native, js/wasm under node, and wasip1.
# Run inside this directory's devbox: devbox run ./tests.sh
set -u
here=$(cd "$(dirname "$0")" && pwd)
cd "$here/../.."
logs=$(mktemp -d)
trap 'rm -rf "$logs"' EXIT

# summary prints the first panic, failure or compile error of a log, and its last line.
summary() {
  first=$(grep -m1 -E '^panic:|^--- FAIL|\.go:[0-9]+:[0-9]+: ' "$1" | sed 's|^.*/pkg/mod/||' | cut -c1-110)
  printf '%s | %s\n' "$first" "$(tail -1 "$1" | cut -c1-60)"
}

for p in tree wire component stream form read token interpreter native live; do
  for target in native wasm wasip1; do
    flags=""
    [ "$target" = native ] || flags="-target=$target"
    tinygo test $flags ./$p > "$logs/$p.$target" 2>&1
    printf '%-12s %-7s rc=%s  %s\n' "$p" "$target" "$?" "$(summary "$logs/$p.$target")"
  done
done

echo "== wasip1, without the tests of a recovered panic or a t.Skip"
for spec in 'tree TestSetRejectsNil' 'component TestMatchKey' 'stream TestConsumeWarnsBelowMinusOne' \
  'interpreter TestWithIDRejectsAnEmptyID|TestWithIDRejectsASeparator|TestWarnReachesTheEffects' \
  'native TestCrashedMountRepliesWithACrashAndGoesDead'; do
  p=${spec%% *}
  tinygo test -target=wasip1 -skip "${spec#* }" ./$p > "$logs/$p.skip" 2>&1
  printf '%-12s wasip1  rc=%s  %s\n' "$p" "$?" "$(summary "$logs/$p.skip")"
done
