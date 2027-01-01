import { parseArgs } from "node:util";
import { setup } from "../services/setup.ts";

const USAGE = "usage: potluck setup <event.json>";

async function main(args: string[]): Promise<number> {
  const { positionals } = parseArgs({ args, allowPositionals: true, options: {} });
  const [command, path, ...extra] = positionals;
  if (command !== "setup" || path === undefined || extra.length > 0) {
    console.error(USAGE);
    return 2;
  }
  await setup(path);
  return 0;
}

main(process.argv.slice(2)).then(
  (status) => {
    process.exitCode = status;
  },
  (error: unknown) => {
    console.error(`potluck: ${error instanceof Error ? error.message : String(error)}`);
    process.exitCode = error instanceof TypeError ? 2 : 1;
  },
);
