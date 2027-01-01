import { writeSigns } from "../services/writeSigns.ts";

const args = process.argv.slice(2);

if (args.length === 3 && args[0] === "write") {
  try {
    console.log(await writeSigns(args[1] as string, args[2] as string));
  } catch (error) {
    process.exitCode = 1;
    console.error(`signpost: ${error instanceof Error ? error.message : "it failed"}`);
  }
} else {
  process.exitCode = 2;
  console.error("usage: signpost write <signs.json> <folder>");
}
