import type { Finding } from "../model/finding.ts";
import { readGlossary } from "../stores/glossaryFile.ts";
import { checkGlossary } from "./checkGlossary.ts";

export async function runChecks(paths: readonly string[]): Promise<Finding[]> {
  const findings: Finding[] = [];
  for (const path of paths) findings.push(...checkGlossary(path, await readGlossary(path)));
  return findings;
}
