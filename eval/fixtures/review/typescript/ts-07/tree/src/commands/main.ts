import { summary } from "../model/finding.ts";
import { check } from "../services/check.ts";

async function run([command, folder, ...extra]: string[]): Promise<0 | 1 | 2> {
  if (command !== "check" || folder === undefined || extra.length > 0) {
    console.error("usage: seedbank check <folder>");
    return 2;
  }
  const { records, findings } = await check(folder);
  for (const { file, rule, text } of findings) console.log(`${file} ${rule} ${text}`);
  console.log(summary(records, findings.length));
  return findings.length === 0 ? 0 : 1;
}

run(process.argv.slice(2)).then(
  (status) => {
    process.exitCode = status;
  },
  (error: unknown) => {
    console.error(`seedbank: ${error instanceof Error ? error.message : error}`);
    process.exitCode = 1;
  },
);
