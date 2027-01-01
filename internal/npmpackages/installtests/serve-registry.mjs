import { startRegistry } from "./local-registry.mjs";

// Serves until its standard input closes, so that it can't outlive the program that started it.
const registry = await startRegistry(process.argv[2]);
console.log(JSON.stringify({ url: registry.url, token: registry.token }));
for await (const _ of process.stdin);
await registry.stop();
