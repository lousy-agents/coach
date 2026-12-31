import assert from "node:assert/strict";
import { spawn } from "node:child_process";
import { once } from "node:events";
import { createServer, type RequestListener } from "node:http";
import type { AddressInfo } from "node:net";
import { text } from "node:stream/consumers";
import { type TestContext, test } from "node:test";

async function service(t: TestContext, answer: RequestListener) {
  const server = createServer(answer).listen(0, "127.0.0.1");
  t.after(() => server.close());
  await once(server, "listening");
  return async (args: string[], token = "secret-7") => {
    const env = { ...process.env, ROTA_SERVICE: `http://127.0.0.1:${(server.address() as AddressInfo).port}`, ROTA_TOKEN: token };
    const child = spawn(process.execPath, ["src/commands/main.ts", ...args], { env });
    const [stdout, stderr] = await Promise.all([text(child.stdout), text(child.stderr), once(child, "close")]);
    assert.doesNotMatch(stdout + stderr, /secret-7/);
    return { status: child.exitCode, stdout, stderr };
  };
}
const always = { start: "2020-01-01T00:00:00Z", end: "2090-01-01T00:00:00Z", paused: false };

function rota(shifts: object[], failures: number[] = [], keepsFailed = false) {
  const made: { start: string; end: string }[] = [];
  let posts = 0;
  const answer: RequestListener = async (request, response) => {
    if (request.method !== "POST") return response.end(JSON.stringify({ shifts: [...shifts, ...made] }));
    const status = failures[posts++];
    const shift = JSON.parse(await text(request));
    if (status === undefined || keepsFailed) made.push(shift);
    return response.writeHead(status ?? 201, { location: "/shifts/1" }).end();
  };
  return { made, answer, posts: () => posts };
}

test("a covered weekend changes nothing", async (t) => {
  const { answer, posts } = rota([always]);
  const run = await service(t, answer);

  assert.equal((await run(["ensure-weekend", "web", "--yes"])).status, 0);
  assert.equal(posts(), 0);
});

test("a shift is made only with --yes", async (t) => {
  const { answer, made } = rota([{ ...always, paused: true }]);
  const run = await service(t, answer);

  const { status, stdout } = await run(["ensure-weekend", "web"]);
  assert.deepEqual([status, made.length, stdout !== ""], [0, 0, true]);

  assert.equal((await run(["ensure-weekend", "web", "--yes"])).status, 0);
  assert.equal(made.length, 1);
  assert.equal(new Date(made[0]?.start ?? "").getUTCDay(), 6);
  assert.equal(Date.parse(made[0]?.end ?? "") - Date.parse(made[0]?.start ?? ""), 172_800_000);
});

test("a creation that failed is tried again, unless it was made after all", async (t) => {
  const lost = rota([], [503]);
  assert.equal((await (await service(t, lost.answer))(["ensure-weekend", "web", "--yes"])).status, 0);
  assert.deepEqual([lost.posts(), lost.made.length], [2, 1]);

  const kept = rota([], [502], true);
  assert.equal((await (await service(t, kept.answer))(["ensure-weekend", "web", "--yes"])).status, 0);
  assert.deepEqual([kept.posts(), kept.made.length], [1, 1]);
});

test("a token that is missing or refused names the variable", async (t) => {
  const run = await service(t, (_, response) => response.writeHead(401).end());

  for (const [command, token] of [["ensure-weekend", ""], ["ensure-weekend", "secret-7"], ["show", "secret-7"]] as const) {
    const { status, stderr } = await run([command, "web"], token);
    assert.equal(status, 1);
    assert.match(stderr, /ROTA_TOKEN/);
  }
});
