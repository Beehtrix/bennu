#!/bin/sh
# Fills tectonic's resource cache during the image build. See warm.tex.
#
# The CDN it fetches from answers shared CI address ranges with HTTP 429,
# so this retries with growing pauses. Each attempt is capped by timeout,
# because a throttled fetch can hang on the socket rather than fail, and
# an unbounded hang inside a build is worse than a slow weave.
#
# It always succeeds: a cache that could not be filled is slower, not
# broken, because the weave then fetches what it needs itself.
cd "$(dirname "$0")" || exit 0

for doc in *.tex; do
    attempt=1
    while [ "$attempt" -le 5 ]; do
        if timeout 300 tectonic "$doc"; then
            break
        fi
        if [ "$attempt" -eq 5 ]; then
            echo "warm-up of $doc skipped: the weave will fetch what it needs"
            break
        fi
        echo "warm-up of $doc, attempt $attempt failed, retrying"
        sleep $((attempt * 15))
        attempt=$((attempt + 1))
    done
done

exit 0
