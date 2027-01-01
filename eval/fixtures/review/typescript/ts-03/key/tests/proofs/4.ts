import { report } from "../proof.ts";

await report(async () => {
  const { firstEntries } = await import("../../src/stores/folderList.ts");
  let open = 0;
  const endless = async () => {
    open += 1;
    const close = async () => { open -= 1; };
    return { read: async () => ({ name: "x", isDirectory: () => false }), close, [Symbol.asyncDispose]: close };
  };
  await firstEntries("unused", 2, endless);
  return open === 0;
});
