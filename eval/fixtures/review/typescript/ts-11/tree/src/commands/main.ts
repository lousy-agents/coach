import { list } from "../services/list.ts";

async function main(): Promise<void> {
  const [command, path, ...extra] = process.argv.slice(2);
  if (command !== "list" || path === undefined || extra.length > 0) {
    process.exitCode = 2;
    return console.error("usage: almanac list <books.json>");
  }
  for (const { title, edition } of await list(path)) console.log(`${title}, ${edition}`);
}

main().catch((error: unknown) => {
  process.exitCode = 1;
  console.error("almanac:", error instanceof Error ? error.message : error);
});
