#!/usr/bin/env bash
# Every KAOS image in the chart has to be one that CI publishes, at one version.
# With --published it also has to exist in the registry already.
# Usage: check_images.sh VERSION [--published]
set -euo pipefail

VERSION="${1:?usage: check_images.sh VERSION [--published]}"
ROOT="$(cd "$(dirname "$0")/../../.." && pwd)"
VALUES="$ROOT/operator/chart/values.yaml"
WORKFLOW="$ROOT/.github/workflows/reusable-build-images.yaml"
FAIL=0

# The operator's repository and tag are separate fields in the values.
OPERATOR_TAG="$(awk '$1 == "tag:" { print $2; exit }' "$VALUES")"
IMAGES="$(grep -oE 'axsauze/kaos-[a-z-]+(:[^"[:space:]]+)?' "$VALUES" |
    sed -E "s#^([^:]+)\$#\1:$OPERATOR_TAG#")"
[ -n "$IMAGES" ] || { echo "FAIL - no KAOS image found in $VALUES"; exit 1; }

for image in $IMAGES; do
    problem=""
    grep -qE "${image%%:*}([^a-z-]|\$)" "$WORKFLOW" || problem="no CI job publishes it"
    [ "${image#*:}" = "$VERSION" ] || problem="${problem:+$problem, }its version isn't $VERSION"
    if [ -z "$problem" ] && [ "${2:-}" = "--published" ]; then
        docker manifest inspect "$image" >/dev/null || problem="it isn't in the registry"
    fi
    if [ -n "$problem" ]; then
        echo "FAIL - $image: $problem"
        FAIL=1
    else
        echo "ok   - $image"
    fi
done
exit $FAIL
