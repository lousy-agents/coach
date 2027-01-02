import { report } from "../proof.ts";

await report(async () => {
  const { parseLevels } = await import("../../src/model/levels.ts");
  try {
    parseLevels('{"levels":{"fog/dence":"off"}}');
    return false;
  } catch {
    return true;
  }
});
