import { report } from "../proof.ts";

await report(async () => {
  const { runSteps } = await import("../../src/services/runSteps.ts");
  let made = false;
  const nothing = () => {};
  const folder = async () => {
    await new Promise((done) => setTimeout(done, 20));
    made = true;
  };
  await runSteps([{ kind: "folder", target: "f", done: false }], { folder, menu: nothing, sheet: nothing });
  return made;
});
