import { loadPlan, roomNames } from "../services/plans.ts";

export interface Output {
  out(line: string): void;
  err(line: string): void;
}

const USAGE = "usage: boxwise rooms <plan.json>";

export async function run(args: readonly string[], output: Output): Promise<number> {
  const [command, path] = args;
  if (path === undefined) {
    output.err(USAGE);
    return 2;
  }
  try {
    switch (command) {
      case "rooms":
        for (const room of roomNames(await loadPlan(path))) output.out(room);
        return 0;
      default:
        output.err(USAGE);
        return 2;
    }
  } catch (error) {
    output.err(`boxwise: ${error instanceof Error ? error.message : String(error)}`);
    return 1;
  }
}
