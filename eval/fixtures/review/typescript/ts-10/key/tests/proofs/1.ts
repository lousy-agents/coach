import { report } from "../proof.ts";

await report(async () => {
  const { atLevels } = await import("../../src/model/levels.ts");
  const alert = { rule: "tide/low", level: "notice" as const, text: "" };
  const [changed] = atLevels([alert], new Map([["tide/low", "alarm" as const]]));
  if (changed?.level !== "alarm") throw new Error("the level is not changed");
  return alert.level === "notice";
});
