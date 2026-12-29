// pctx only accepts requests whose Host is localhost and has no option for it.
// This passes the requests of other pods on to it, with that Host.
import http from "node:http";

const upstream = { host: "127.0.0.1", port: 8001 };

http
  .createServer((req, res) => {
    const headers = { ...req.headers, host: `${upstream.host}:${upstream.port}` };
    const forwarded = http.request(
      { ...upstream, method: req.method, path: req.url, headers },
      (reply) => {
        res.writeHead(reply.statusCode, reply.headers);
        reply.pipe(res);
      },
    );
    forwarded.on("error", () => res.headersSent ? res.destroy() : res.writeHead(502).end());
    res.on("close", () => forwarded.destroy());
    req.pipe(forwarded);
  })
  .listen(8000, "0.0.0.0");
