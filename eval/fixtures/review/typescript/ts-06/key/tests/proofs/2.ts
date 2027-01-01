import { report } from "../proof.ts";

await report(async () => {
  const { withTools } = await import("../../src/model/kit.ts");
  const kit = { tools: [{ name: "go", version: "1" }] };
  const { tools } = withTools(kit, [{ name: "node", version: "2" }]);
  if (tools.length !== 2) throw new Error("the tool is not added");
  return kit.tools.length === 1;
});
