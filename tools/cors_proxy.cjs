const http = require("http");
const https = require("https");
const PORT = 8090;
const TARGET = "xen-flow-api.vercel.app";

const server = http.createServer((req, res) => {
  // CORS preflight
  res.setHeader("Access-Control-Allow-Origin", req.headers.origin || "*");
  res.setHeader("Access-Control-Allow-Credentials", "true");
  res.setHeader("Access-Control-Allow-Headers", "Authorization, Content-Type, X-Request-Id");
  res.setHeader("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS");
  if (req.method === "OPTIONS") { res.statusCode = 204; res.end(); return; }

  const opts = {
    hostname: TARGET,
    port: 443,
    path: req.url,
    method: req.method,
    headers: { ...req.headers, host: TARGET },
  };
  const proxyReq = https.request(opts, (proxyRes) => {
    res.statusCode = proxyRes.statusCode;
    for (const [k, v] of Object.entries(proxyRes.headers)) {
      if (k.toLowerCase() === "transfer-encoding") continue;
      res.setHeader(k, v);
    }
    res.setHeader("Access-Control-Allow-Origin", req.headers.origin || "*");
    res.setHeader("Access-Control-Allow-Credentials", "true");
    proxyRes.pipe(res);
  });
  proxyReq.on("error", (e) => { res.statusCode = 502; res.end(String(e)); });
  req.pipe(proxyReq);
});
server.listen(PORT, () => console.log("proxy on", PORT));
