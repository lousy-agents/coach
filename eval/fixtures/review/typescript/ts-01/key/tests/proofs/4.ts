import { report } from "../proof.ts";

await report(async () => {
  const { readGlossary } = await import("../../src/stores/glossaryFile.ts");
  let opened = 0;
  const wide = async () => {
    opened += 1;
    return {
      read: async (buffer: Uint8Array) => {
        buffer.set([0xff, 0xfe]);
        return { bytesRead: 2 };
      },
      readFile: async () => "",
      close: async () => { opened -= 1; },
    };
  };
  if (await readGlossary("unused", wide).then(() => true, () => false)) throw new Error("a UTF-16 glossary is read");
  return opened === 0;
});
