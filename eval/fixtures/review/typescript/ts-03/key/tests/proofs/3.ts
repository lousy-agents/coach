import { report } from "../proof.ts";

await report(async () => {
  const { parseSkipList } = await import("../../src/model/skipList.ts");
  const refused = (value: string) => {
    try {
      parseSkipList(value);
      return false;
    } catch {
      return true;
    }
  };
  if (refused("drafts")) throw new Error("a plain name is refused");
  return refused("north/drafts") && refused("..");
});
