import { once } from "node:events";
import { createServer } from "node:http";
import type { AddressInfo } from "node:net";
import { report } from "../proof.ts";

process.on("unhandledRejection", () => {});

await report(async () => {
  const server = createServer((_, response) => response.writeHead(422).end("the shift is too long")).listen(0, "127.0.0.1");
  await once(server, "listening");
  const { port } = server.address() as AddressInfo;
  Object.assign(process.env, { ROTA_SERVICE: `http://127.0.0.1:${port}`, ROTA_TOKEN: "proof" });
  const { createShift } = await import("../../src/stores/rotaService.ts");
  return createShift("web", { start: "", end: "", paused: false }).then(() => false, () => true);
});
