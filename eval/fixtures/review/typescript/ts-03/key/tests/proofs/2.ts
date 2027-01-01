import { report } from "../proof.ts";

await report(async () => {
  const { joinWalks } = await import("../../src/model/walk.ts");
  const first = { notes: ["b"], unreadable: ["q"], stopped: false };
  joinWalks([first, { notes: ["a"], unreadable: ["p"], stopped: false }]);
  return first.notes.join() === "b" && first.unreadable.join() === "q";
});
