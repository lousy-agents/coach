// The only way out of an agent's network: a proxy that opens tunnels to the hosts in ALLOWED_HOSTS and to nothing else.
import http from "node:http";
import net from "node:net";

const allowed = new Set((process.env.ALLOWED_HOSTS ?? "").split(",").filter(Boolean));
const server = http.createServer((request, response) => {
  console.log(`refused ${request.method} ${request.headers.host ?? ""}`);
  response.writeHead(403).end();
});
server.on("connect", (request, client, head) => {
  client.on("error", () => client.destroy());
  if (!allowed.has(request.url)) {
    console.log(`refused CONNECT ${request.url}`);
    client.end("HTTP/1.1 403 Forbidden\r\n\r\n");
    return;
  }
  const [host, port] = request.url.split(":");
  const upstream = net.connect(Number(port), host, () => {
    client.write("HTTP/1.1 200 Connection Established\r\n\r\n");
    upstream.write(head);
    upstream.pipe(client);
    client.pipe(upstream);
  });
  upstream.on("error", () => client.destroy());
  client.on("close", () => upstream.destroy());
  upstream.on("close", () => client.destroy());
});
server.listen(3128, "0.0.0.0", () => console.log("ready"));
