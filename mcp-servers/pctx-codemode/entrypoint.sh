#!/bin/bash
set -e

# Write pctx config from environment variable
if [ -n "$PCTX_CONFIG" ]; then
    echo "$PCTX_CONFIG" > /app/pctx.json
    echo "pctx config written to /app/pctx.json"
else
    echo "ERROR: PCTX_CONFIG environment variable is required"
    echo "Expected JSON config like:"
    echo '{"name":"unified","version":"1.0.0","servers":[{"name":"echo","url":"http://..."}]}'
    exit 1
fi

# Display config for debugging (redacted secrets)
echo "Starting pctx with config:"
cat /app/pctx.json | sed 's/"token":[^,}]*/"token":"***"/g'

# pctx refuses requests whose Host isn't localhost, so it listens on localhost only,
# and the forwarder takes the requests of other pods on port 8000.
node /app/proxy.mjs &
exec pctx code-mode start --host 127.0.0.1 --port 8001 --config /app/pctx.json
