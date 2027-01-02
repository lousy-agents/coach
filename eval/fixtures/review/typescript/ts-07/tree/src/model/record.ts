import type { Finding } from "./finding.ts";

export interface SeedRecord {
  readonly species: string;
  readonly origin: string;
  readonly viability: number;
}

export function checkRecord(file: string, { origin, viability }: SeedRecord): Finding[] {
  const findings: Finding[] = [];
  if (origin.trim() === "") findings.push({ file, rule: "record/no-origin", text: "the origin is empty" });
  if (viability < 0.5) findings.push({ file, rule: "record/old", text: `only ${Math.round(viability * 100)}% still grow` });
  return findings;
}
