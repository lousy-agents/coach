import { show } from "../services/show.ts";

const USAGE = "usage: cargolist show <list.json>";

const COMMANDS: Record<string, (path: string) => Promise<string[]>> = { show };

async function main(name = "", path = "", ...extra: string[]): Promise<number> {
  const command = Object.hasOwn(COMMANDS, name) ? COMMANDS[name] : undefined;
  if (command === undefined || path === "" || extra.length > 0) {
    console.error(USAGE);
    return 2;
  }
  try {
    for (const line of await command(path)) console.log(line);
    return 0;
  } catch (error) {
    console.error(`cargolist: ${error instanceof Error ? error.message : error}`);
    return 1;
  }
}

process.exitCode = await main(...process.argv.slice(2));
