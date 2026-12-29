# pctx-codemode MCP Server - Unified MCP aggregator with Code Mode
# Based on https://github.com/portofcontext/pctx
FROM node:22-slim

WORKDIR /app

# Install system dependencies (libssl required by pctx Rust binary)
RUN apt-get update && apt-get install -y --no-install-recommends \
    libssl3 \
    ca-certificates \
    && rm -rf /var/lib/apt/lists/*

# Pinned: since 0.7.3 pctx refuses every request whose Host isn't localhost, with no
# option to change it, so other pods can't reach it. 1.0.0 also renames `pctx mcp`.
RUN npm install -g @portofcontext/pctx@0.7.2

# Copy entrypoint script
COPY entrypoint.sh /app/entrypoint.sh
RUN chmod +x /app/entrypoint.sh

# Default port for MCP HTTP transport
EXPOSE 8000

# Run the entrypoint which writes config and starts pctx
ENTRYPOINT ["/app/entrypoint.sh"]
