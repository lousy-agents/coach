import { parseArgs } from "node:util";
import { runChecks } from "../services/runChecks.ts";
import { formatText } from "../services/textFormat.ts";

const USAGE = "usage: spellbinder check <glossary>...";

async function main(args: string[]): Promise<number> {
  const { positionals } = parseArgs({ args, allowPositionals: true, options: {} });
  const [command, ...paths] = positionals;
  if (command !== "check" || paths.length === 0) {
    process.stderr.write(`${USAGE}\n`);
    return 2;
  }
  const findings = await runChecks(paths);
  process.stdout.write(formatText(findings));
  return findings.some((finding) => finding.severity === "error") ? 1 : 0;
}

try {
  process.exitCode = await main(process.argv.slice(2));
} catch (error) {
  process.stderr.write(`spellbinder: ${error instanceof Error ? error.message : String(error)}\n`);
  process.exitCode = error instanceof TypeError ? 2 : 1;
}
