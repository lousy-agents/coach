import { report } from "../proof.ts";

await report(async () => {
  const { isUtf16 } = await import("../../src/stores/glossaryFile.ts");
  let opened = 0;
  const openHandle = async () => {
    opened += 1;
    return { read: async () => ({ bytesRead: 1 }), close: async () => { opened -= 1; } };
  };
  await isUtf16("unused", openHandle);
  return opened === 0;
});
