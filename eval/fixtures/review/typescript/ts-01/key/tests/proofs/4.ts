import { report } from "../proof.ts";

await report(async () => {
  const { readGlossary } = await import("../../src/stores/glossaryFile.ts");
  let opened = 0;
  const close = async () => { opened -= 1; };
  const wide = async () => {
    opened += 1;
    return { readFile: async () => Buffer.from([0xff, 0xfe]), close, [Symbol.asyncDispose]: close };
  };
  if (await readGlossary("unused", wide).then(() => true, () => false)) throw new Error("a UTF-16 glossary is read");
  return opened === 0;
});
