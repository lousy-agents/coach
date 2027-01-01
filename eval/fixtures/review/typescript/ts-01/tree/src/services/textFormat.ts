import type { Finding } from "../model/finding.ts";

export function formatText(findings: readonly Finding[]): string {
  return findings.map((finding) => `${finding.file}:${finding.line} ${finding.severity} ${finding.message} (${finding.rule})\n`).join("");
}
