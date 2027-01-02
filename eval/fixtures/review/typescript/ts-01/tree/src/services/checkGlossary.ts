import type { Finding } from "../model/finding.ts";

const LONGEST_TERM = 40;

export function checkGlossary(file: string, text: string): Finding[] {
  const firstLines = new Map<string, number>();
  const findings: Finding[] = [];
  for (const [index, raw] of text.split(/\r?\n/).entries()) {
    if (raw.trim() === "" || raw.startsWith("#")) continue;
    findings.push(...checkEntry(file, index + 1, raw, firstLines));
  }
  return findings;
}

// checkEntry adds the entry's term to firstLines.
function checkEntry(file: string, line: number, raw: string, firstLines: Map<string, number>): Finding[] {
  const colon = raw.indexOf(":");
  const term = (colon < 0 ? raw : raw.slice(0, colon)).trim();
  const found: Finding[] = [];
  if (colon < 0 || raw.slice(colon + 1).trim() === "") {
    found.push({ file, line, rule: "entry/no-definition", severity: "error", message: `"${term}" has no definition` });
  }
  const earlier = firstLines.get(term.toLowerCase());
  if (earlier !== undefined) {
    found.push({ file, line, rule: "entry/duplicate", severity: "error", message: `"${term}" is already defined on line ${earlier}` });
  } else {
    firstLines.set(term.toLowerCase(), line);
  }
  if (term.length > LONGEST_TERM) {
    found.push({ file, line, rule: "entry/long-term", severity: "warning", message: `"${term.slice(0, 20)}..." is longer than ${LONGEST_TERM} characters` });
  }
  return found;
}
