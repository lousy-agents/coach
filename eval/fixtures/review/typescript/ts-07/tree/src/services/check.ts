import type { Finding } from "../model/finding.ts";
import { checkRecord, type SeedRecord } from "../model/record.ts";
import { recordFiles, recordText } from "../stores/records.ts";

export interface Check {
  readonly records: number;
  readonly findings: Finding[];
}

export async function check(folder: string): Promise<Check> {
  const files = await recordFiles(folder);
  const texts = await Promise.all(files.map((file) => recordText(folder, file)));
  const findings = texts.flatMap((text, index) => checkRecord(files[index] ?? "", JSON.parse(text) as SeedRecord));
  return { records: files.length, findings };
}
