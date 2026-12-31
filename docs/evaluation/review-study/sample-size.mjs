// Prints sample-size.md from protocol.draft.json. Rerun: node sample-size.mjs | diff - sample-size.md
import { readFileSync } from "node:fs";

const { sample, invocations, matching, pilot, claims, alpha_two_sided: alpha } = JSON.parse(
  readFileSync(new URL("./protocol.draft.json", import.meta.url), "utf8"),
);
const run = invocations.per_block, planning = sample.planning, primary = Object.keys(claims).length;

function normalCdf(x) {
  // Marsaglia's series; exact to double precision for |x| < 7.
  if (x < -7) return 0;
  if (x > 7) return 1;
  let term = x, sum = x;
  for (let k = 3; Math.abs(term) > 1e-17; k += 2) sum += term *= (x * x) / k;
  return 0.5 + sum * Math.exp((-x * x) / 2) / Math.sqrt(2 * Math.PI);
}

// P(T <= t) for Student's t with noncentrality delta, by integrating over the scaled chi variable.
function tCdf(t, df, delta = 0) {
  const sd = 1 / Math.sqrt(2 * df), lo = Math.max(1e-9, 1 - 9 * sd), hi = 1 + 9 * sd, steps = 600, h = (hi - lo) / steps;
  let area = 0, total = 0;
  for (let i = 0; i <= steps; i++) {
    const s = lo + i * h, w = i === 0 || i === steps ? 1 : i % 2 ? 4 : 2;
    const density = w * Math.exp((df - 1) * Math.log(s) - (df * (s * s - 1)) / 2);
    total += density;
    area += density * normalCdf(t * s - delta);
  }
  return area / total;
}

function bisect(f, lo, hi) {
  for (let i = 0; i < 60; i++) { const mid = (lo + hi) / 2; if (f(mid) < 0) lo = mid; else hi = mid; }
  return (lo + hi) / 2;
}
const tCritical = (tail, df) => bisect((t) => tCdf(t, df) - (1 - tail), 0, 60);


const sum = (names) => names.reduce((total, name) => total + run[name], 0);
const block = sum(Object.keys(run)), repeated = sum(sample.repeated_arms);
const labelling = invocations.labellers * Math.ceil(matching.labelled_sample / invocations.labelled_findings_per_call);
const pilotRuns = 2 * pilot.tasks_per_language * (block + invocations.pilot_extra_reviews_per_block);
const main = (tasks) => 2 * tasks * block;
const repeats = 2 * sample.repeated_tasks_per_language * sample.extra_runs_on_repeated_tasks * repeated;
const total = (tasks) => main(tasks) + repeats + pilotRuns + labelling;
const planted = (tasks) => (tasks * sample.tasks_with_problems_per_language) / sample.tasks_per_language;

// Variance of one task's difference in gap rate, over the given number of planted problems.
const taskVariance = (problems, i) =>
  (planning.problem_difference_variance[i] / problems) * (1 + (problems - 1) * planning.correlation_within_task[i]);
const half = (tail, tasks, variance, strata = 2) => tCritical(tail, tasks - strata) * Math.sqrt(variance / tasks);
const plain = alpha / 2, corrected = alpha / primary / 2;

const chance = (difference, i) => {
  const df = withProblems - 2, se = Math.sqrt(taskVariance(all, i) / withProblems);
  return `${Math.round(100 * (1 - tCdf(tCritical(corrected, df), df, difference / se)))}%`;
};

const f2 = (x) => x.toFixed(2), n0 = (x) => x.toLocaleString("en-US");
const range = (tail, tasks, problems, strata) =>
  [0, 1].map((i) => f2(half(tail, tasks, taskVariance(problems, i), strata))).map((x) => `±${x}`).join(" to ");
const ratio = (tail, tasks) => `×/÷ ${f2(Math.exp(half(tail, tasks, planning.cost_log_sd ** 2)))}`;
const table = (head, rows) => [head, head.map(() => "---"), ...rows].map((r) => `| ${r.join(" | ")} |`).join("\n");

const tasks = sample.tasks_per_language, withProblems = sample.tasks_with_problems_per_language;
const perTask = sample.planted_problems_per_task, all = perTask.inside + perTask.outside;
const shared = run.none + run.blind;
const perExperiment = (mode) => tasks * (shared + run[`coach_${mode}`] + run[`coach_${mode}_then_blind`]);

console.log(`# Size, run counts and expected intervals

Printed by \`sample-size.mjs\` from \`protocol.draft.json\`. Do not edit it by hand. A run is one \`claude -p\` process.

## Runs

${table(["Part", "Calculation", "Runs"], [
  ["Runs in a block", Object.entries(run).map(([k, v]) => `${k} ${v}`).join(", "), block],
  ["Each of A1 and A2", `${tasks} × ${perExperiment("hook") / tasks}`, perExperiment("hook")],
  ["Each of B1 and B2", `${tasks} × ${perExperiment("tool") / tasks}`, perExperiment("tool")],
  ["Shared by A and B in one language", `${tasks} × ${shared}, counted once`, tasks * shared],
  ["All blocks", `2 × ${tasks} × ${block}`, main(tasks)],
  ["Repeats", `2 × ${sample.repeated_tasks_per_language} tasks × ${sample.extra_runs_on_repeated_tasks} × ${repeated}`, repeats],
  ["Pilot", `2 × ${pilot.tasks_per_language} × ${block + invocations.pilot_extra_reviews_per_block}`, pilotRuns],
  ["Labelling", `${matching.labelled_sample} findings, ${invocations.labelled_findings_per_call} a run, ${invocations.labellers} labellers`, labelling],
  ["**Total**", `${(total(tasks) / invocations.assumed_per_week).toFixed(1)} weeks at an assumed ${invocations.assumed_per_week} a week`, `**${n0(total(tasks))}**`],
])}

Runs repeated after a usage limit or a fault come on top and are not estimated.

## Expected half-widths, per experiment

The labels use the corrected intervals: ${primary} primary claims in an experiment, each at 1 − ${alpha}/${primary}. The plain 95% intervals are for description. All of them come from variation between tasks. The repeated runs are not in them.

${table(["Comparison", "Tasks", "Corrected, for the label", "Plain 95%"], [
  ["Gap rate, all problems", withProblems, range(corrected, withProblems, all), range(plain, withProblems, all)],
  ["Time or tokens, as a ratio", tasks, ratio(corrected, tasks), ratio(plain, tasks)],
  ["Gap rate, inside or outside only", withProblems, "no label", range(plain, withProblems, perTask.inside)],
  ["Gap rate, synthetic tasks only", sample.sources.synthetic.with_problems, "no label", range(plain, sample.sources.synthetic.with_problems, all, 1)],
  ["Gap rate, real commits only", sample.sources.real_commit.with_problems, "no label", range(plain, sample.sources.real_commit.with_problems, all, 1)],
])}

Correcting over all ${4 * primary} primary claims at once would give ${range(corrected / 4, withProblems, all)} on the gap rate and ${ratio(corrected / 4, tasks)} on time and tokens.

The labels come from bootstrap-t intervals on the ratio of means. These widths use Student's t on paired differences, and on the log scale for cost, so they are close but not the same.

How often a true difference in gap rate gets a label, at the high and at the low planning variance:

${table(["True difference", "Labelled"], sample.planned_differences_to_detect.map((d) => [f2(d), `${chance(d, 1)} to ${chance(d, 0)}`]))}

## Other budgets

${table(["Tasks per language", "Total runs", "Gap rate, corrected", "Time or tokens, corrected"], [20, 30, 40, 50, 75, 100].map((n) => [
  n === tasks ? `**${n}**` : n, n0(total(n)), range(corrected, planted(n), all), ratio(corrected, n),
]))}

Three runs of every main arm on all ${tasks} tasks would take ${n0(main(tasks) + 2 * tasks * sample.extra_runs_on_repeated_tasks * repeated + pilotRuns + labelling)} runs in all.

## Where the widths come from

They are planning values, and the pilot replaces them. For one planted problem, the variance of the difference between two methods is taken as ${planning.problem_difference_variance.join(" to ")} (0.5 is what two unrelated methods that each miss half would give), and the correlation between problems in one task as ${planning.correlation_within_task.join(" to ")}. The standard deviation of the paired difference in cost is taken as ${planning.cost_log_sd} on the log scale, which is a guess.`);
