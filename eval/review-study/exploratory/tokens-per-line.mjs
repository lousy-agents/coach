// Prints the tables of tokens-per-line.md: node eval/review-study/exploratory/tokens-per-line.mjs
import { readFileSync } from "node:fs";

const study = new URL("../", import.meta.url);
const read = (path) => JSON.parse(readFileSync(new URL(path, study), "utf8"));
const arms = ["blind", "coach_tool", "coach_hook"];

const newTokens = (t) => t.uncached_input + t.cache_write + t.output;
const changedLines = (diff) => {
  let inHunk = false;
  let count = 0;
  for (const line of diff.split("\n")) {
    if (line.startsWith("diff --git ")) inHunk = false;
    else if (line.startsWith("@@ ")) inHunk = true;
    else if (inHunk && /^[+-]/.test(line)) count++;
  }
  return count;
};
const mean = (values) => values.reduce((a, b) => a + b, 0) / values.length;
const correlation = (xs, ys) => {
  const [mx, my] = [mean(xs), mean(ys)];
  const sum = (f) => xs.reduce((total, x, i) => total + f(x - mx, ys[i] - my), 0);
  return sum((x, y) => x * y) / Math.sqrt(sum((x) => x * x) * sum((_, y) => y * y));
};

const rows = Object.entries(read("analysis.json").languages).flatMap(([language, { tasks }]) =>
  tasks.map((task) => {
    const author = read(`records/confirmatory/${task.task}.author.1.1.json`);
    const tokens = Object.fromEntries(task.arms.map((arm) => [arm.arm, newTokens(arm.mean_tokens)]));
    return { language, id: task.task, origin: author.task.origin, lines: changedLines(author.trees.at(-1).diff), ...tokens };
  }),
);

const group = (name, chosen) => {
  const lines = mean(chosen.map((r) => r.lines));
  const cells = arms.map((arm) => mean(chosen.map((r) => r[arm])));
  const thousand = (n) => `${(n / 1000).toFixed(1)}k`;
  return `| ${name} | ${chosen.length} | ${lines.toFixed(0)} | ${cells.map(thousand).join(" | ")} | ${cells.map((c) => (c / lines).toFixed(1)).join(" | ")} |`;
};
const go = rows.filter((r) => r.language === "go");
const typescript = rows.filter((r) => r.language === "typescript");
console.log(group("Go, all", go));
console.log(group("Go, small programs", go.filter((r) => r.origin === "synthetic")));
console.log(group("Go, in the expr project", go.filter((r) => r.origin !== "synthetic")));
console.log(group("TypeScript, all", typescript));
for (const [name, chosen] of [["Go", go], ["TypeScript", typescript], ["both", rows]]) {
  console.log(`changed lines against blind tokens, ${name}: ${correlation(chosen.map((r) => r.lines), chosen.map((r) => r.blind)).toFixed(2)}`);
}
console.log(`sessions in which the hook caused more work: Go ${go.filter((r) => r.coach_hook > 0).length}, TypeScript ${typescript.filter((r) => r.coach_hook > 0).length}`);
