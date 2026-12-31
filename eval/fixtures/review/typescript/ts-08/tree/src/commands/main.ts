import { show } from "../services/show.ts";

const USAGE = "usage: rotakeeper show <rota>";

async function showCommand(rota: string): Promise<void> {
  for (const { start, end, paused } of await show(rota)) console.log(`${start} to ${end}${paused ? " (paused)" : ""}`);
}

const [command, rota] = process.argv.slice(2);
try {
  if (command === "show" && rota !== undefined) await showCommand(rota);
  else {
    console.error(USAGE);
    process.exitCode = 2;
  }
} catch (error) {
  console.error(`rotakeeper: ${(error as Error).message}`);
  process.exitCode = 1;
}
