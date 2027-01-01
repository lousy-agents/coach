import assert from "node:assert/strict";
import { spawn } from "node:child_process";
import { once } from "node:events";
import { existsSync, mkdtempSync, writeFileSync } from "node:fs";
import { createServer } from "node:http";
import type { AddressInfo } from "node:net";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { text } from "node:stream/consumers";
import { type TestContext, test } from "node:test";

async function school(t: TestContext, books: object[], editions: Record<string, string[]> | number) {
  const asked: string[][] = [];
  const network = createServer((request, response) => {
    const titles = new URLSearchParams(request.url?.split("?")[1]).getAll("title");
    asked.push(titles);
    if (typeof editions === "number") response.writeHead(editions).end("{}");
    else response.end(JSON.stringify(Object.fromEntries(titles.filter((title) => title in editions).map((title) => [title, editions[title]]))));
  }).listen(0, "127.0.0.1");
  t.after(() => network.close());
  await once(network, "listening");
  const path = join(mkdtempSync(join(tmpdir(), "request-")), "books.json");
  writeFileSync(path, JSON.stringify(books));
  const run = async () => {
    const env = { ...process.env, BOOK_INDEX: `http://127.0.0.1:${(network.address() as AddressInfo).port}` };
    const child = spawn(process.execPath, ["src/commands/main.ts", "outdated", path], { env });
    const [stdout, stderr] = await Promise.all([text(child.stdout), text(child.stderr), once(child, "close")]);
    return { status: child.exitCode, stderr, lines: stdout.split("\n").filter(Boolean) };
  };
  return { run, asked, path };
}

test("books with a newer edition are printed in their order", async (t) => {
  const books = [{ title: "Tides", edition: "9.2" }, { title: "Knots & Bends", edition: "2.0" }, { title: "Unknown", edition: "1.0" }, { title: "Charts", edition: "1.9" }];
  const { run, asked } = await school(t, books, { Charts: ["1.10"], "Knots & Bends": ["1.0", "2.0", "3.0-draft"], Tides: ["9.2", "10.0"] });

  const first = await run();

  assert.deepEqual(first, { status: 0, stderr: "", lines: ["Tides, 9.2 -> 10.0", "Charts, 1.9 -> 1.10"] });
  assert.equal(asked.length, 1);
  assert.deepEqual(await run(), first);
  assert.equal(asked.length, 1);
});

test("no request has more than 20 titles, and no title is asked for twice", async (t) => {
  const books = Array.from({ length: 45 }, (_, number) => ({ title: `Book ${number % 41}`, edition: "1.0" }));
  const { run, asked } = await school(t, books, { "Book 40": ["2.0"] });

  assert.deepEqual((await run()).lines, ["Book 40, 1.0 -> 2.0"]);
  assert.deepEqual(asked.map((titles) => titles.length), [20, 20, 1]);
});

test("a refusal is an error, and is not saved", async (t) => {
  const { run, path } = await school(t, [{ title: "Tides", edition: "1.0" }], 503);

  const { status, stderr, lines } = await run();

  assert.deepEqual([status, lines, stderr !== ""], [1, [], true]);
  assert.equal(existsSync(`${path}.editions`), false);
});
