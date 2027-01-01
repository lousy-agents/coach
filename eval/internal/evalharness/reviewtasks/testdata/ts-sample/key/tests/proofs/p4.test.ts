import assert from "node:assert/strict";
import { test } from "node:test";
import { notify } from "../../src/service/notify.ts";

test("notify waits for each message", async () => {
  let done = 0;
  const send = async () => {
    await new Promise((resolve) => setTimeout(resolve, 5));
    done += 1;
  };
  await notify(send, ["a", "b"]);
  assert.equal(done, 2);
});
