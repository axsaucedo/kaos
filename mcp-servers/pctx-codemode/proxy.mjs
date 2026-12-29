// pctx only accepts requests whose Host is localhost and has no option for it.
// This passes the requests of other pods on to it, with that Host.
import http from "node:http";
import net from "node:net";
import { pipeline } from "node:stream";

const upstream = { host: "127.0.0.1", port: 8001 };

const server = http.createServer((req, res) => {
  const headers = { ...req.headers, host: `${upstream.host}:${upstream.port}` };
  const forwarded = http.request(
    { ...upstream, method: req.method, path: req.url, headers },
    (reply) => {
      res.writeHead(reply.statusCode, reply.headers);
      res.flushHeaders(); // an event stream may send its first event much later
      pipeline(reply, res, () => {}); // passes a broken reply on as broken
    },
  );
  forwarded.on("error", () => (res.headersSent ? res.destroy() : res.writeHead(502).end()));
  res.on("close", () => forwarded.destroy());
  req.pipe(forwarded);
});

// The probes look at port 8000, so it opens only once pctx answers.
function listenWhenReady() {
  const probe = net.connect(upstream);
  probe.on("connect", () => {
    probe.destroy();
    server.listen(8000, "0.0.0.0");
  });
  probe.on("error", () => setTimeout(listenWhenReady, 200));
}
listenWhenReady();
