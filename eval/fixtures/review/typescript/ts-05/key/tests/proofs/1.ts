import { report } from "../proof.ts";

await report(async () => {
  const { fillNode } = await import("../../src/model/fill.ts");
  const template = { lines: ["${a}", "b"] };
  const { value } = fillNode(template, { a: "x" });
  if (JSON.stringify(value) !== '{"lines":["x","b"]}') throw new Error("the list is not filled in");
  return template.lines[0] === "${a}";
});
