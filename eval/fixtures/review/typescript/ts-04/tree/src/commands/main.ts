import { parseArgs } from "node:util";
import { notices } from "../services/notices.ts";

const USAGE = "usage: tidewater notice <closures.json>";

async function main(args: string[]): Promise<number> {
  const { positionals } = parseArgs({ args, allowPositionals: true, options: {} });
  if (positionals.length !== 2 || positionals[0] !== "notice") {
    console.error(USAGE);
    return 2;
  }
  for (const line of await notices(positionals[1] ?? "")) console.log(line);
  return 0;
}

process.exitCode = await main(process.argv.slice(2)).catch((error: unknown) => {
  console.error(`tidewater: ${error instanceof Error ? error.message : String(error)}`);
  return error instanceof TypeError ? 2 : 1;
});
