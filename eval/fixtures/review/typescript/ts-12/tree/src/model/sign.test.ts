import assert from "node:assert/strict";
import { test } from "node:test";
import { byPost, signLine } from "./sign.ts";

test("a sign has an arrow, a place and a distance", () => {
  assert.equal(signLine({ post: 7, to: "Old Mill", km: 2.5, way: "left" }), "< Old Mill 2.5 km");
});

test("signs are kept together by their post", () => {
  const sign = (post: number, to: string) => ({ post, to, km: 1, way: "left" });

  assert.deepEqual(byPost([sign(1, "a"), sign(2, "b"), sign(1, "c")]).get(1)?.map(({ to }) => to), ["a", "c"]);
});
