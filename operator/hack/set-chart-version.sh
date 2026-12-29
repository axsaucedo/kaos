#!/usr/bin/env bash
# Sets the version of every KAOS image in the chart's values.
# Usage: set-chart-version.sh VERSION [VALUES_FILE]
set -euo pipefail

VERSION="${1:?usage: set-chart-version.sh VERSION [VALUES_FILE]}"
VALUES="${2:-$(cd "$(dirname "$0")/.." && pwd)/chart/values.yaml}"

# The operator has a separate tag field, all other KAOS images are name:version.
sed -i.bak -E \
    -e "s#^( *tag: *)[0-9][^\"[:space:]]*#\1${VERSION}#" \
    -e "s#(axsauze/kaos-[a-z-]+):[0-9][^\"[:space:]]*#\1:${VERSION}#" \
    "$VALUES"
rm "$VALUES.bak"

grep -E '^ *tag:|axsauze/kaos-' "$VALUES"
