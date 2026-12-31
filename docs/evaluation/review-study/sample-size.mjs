// Prints sample-size.md from protocol.draft.json. Rerun: node sample-size.mjs | diff - sample-size.md
// `--check` exits 1 when the protocol's own numbers do not follow from its inputs.
import { readFileSync } from "node:fs";

const protocol = JSON.parse(readFileSync(new URL("./protocol.draft.json", import.meta.url), "utf8"));
const { sample, invocations, matching, pilot } = protocol;
const alpha = protocol.alpha_two_sided;
const perBlock = invocations.per_block;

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

// Fewest clusters the plan allows: one task per generated program, the maximum per real repository.
const clusters = (tasks) => tasks / 2 + Math.ceil(tasks / 2 / sample.max_commits_per_repository);
const degrees = (tasks) => clusters(tasks) - 2;
const standardError = (variance, tasks) => Math.sqrt((variance * sample.design_effect) / tasks);
const critical = (tests, tasks) => tCritical(alpha / tests / 2, degrees(tasks));
const power = (difference, variance, tasks, tests) =>
  1 - tCdf(critical(tests, tasks), degrees(tasks), difference / standardError(variance, tasks));
const detectable = (variance, tasks, tests) => {
  const crit = critical(tests, tasks), df = degrees(tasks);
  return bisect((delta) => 1 - tCdf(crit, df, delta) - sample.power, 0, 60) * standardError(variance, tasks);
};
const controlsFor = (tasks) => 2 * Math.round((tasks * (1 / sample.tasks_with_problems_share - 1)) / 2);
function tasksNeeded(difference, variance, tests) {
  let tasks = 12;
  while (power(difference, variance, tasks, tests) < sample.power) tasks += 2;
  return tasks;
}
const noWorse = (trueDifference, variance, tasks) => {
  const se = standardError(variance, tasks);
  return tCdf(-tCritical(alpha / 2, degrees(tasks)), degrees(tasks), (trueDifference - protocol.equal_quality_margin) / se);
};
// The saving a cost claim can support: significant, and an estimate that reaches the smallest effect.
function detectableRatio(blocks, tests) {
  const se = sample.planned_cost_log_sd * Math.sqrt(sample.design_effect / blocks);
  const significant = -detectable(sample.planned_cost_log_sd ** 2, blocks, tests);
  const z = bisect((x) => normalCdf(x) - sample.power, 0, 9);
  return Math.exp(Math.min(significant, Math.log(protocol.claims.speed.smallest_effect) - z * se));
}

const all = Object.values(perBlock).reduce((a, b) => a + b);
const { S0, S1, blind, coach_hook_then_blind: hookThen, coach_tool: tool, coach_tool_then_blind: toolThen, self_review: self } = perBlock;
const scopes = [
  { name: "Everything", languages: 2, modes: 2, runs: all },
  { name: "All four experiments, no `_then_blind` arms", languages: 2, modes: 2, runs: all - hookThen - toolThen },
  { name: "One language, hook and tool, no `_then_blind` arms", languages: 1, modes: 2, runs: all - hookThen - toolThen },
  { name: "Tool only, both languages, no `_then_blind` arm", languages: 2, modes: 1, runs: S0 + blind + tool + self },
  { name: "Hook only, both languages, no `_then_blind` arm", languages: 2, modes: 1, runs: S0 + S1 + blind },
  { name: "One experiment (tool, one language), no `_then_blind` arm", languages: 1, modes: 1, runs: S0 + blind + tool + self },
];
const claims = Object.keys(protocol.claims).length;
const testsIn = (scope) => scope.languages * scope.modes * claims;
const labellerRuns = (scope) =>
  invocations.labellers * Math.ceil(((1 + scope.modes) * matching.labelled_sample.blind) / invocations.labelled_findings_per_call);
const overhead = (scope) =>
  pilot.blocks_per_language * scope.languages * (scope.runs + invocations.pilot_extra_reviews_per_block) + labellerRuns(scope);
const runsFor = (scope, tasks) => overhead(scope) + scope.languages * (tasks + controlsFor(tasks)) * scope.runs;
function tasksWithin(scope, budget) {
  let tasks = 0;
  while (runsFor(scope, tasks + 2) <= budget) tasks += 2;
  return tasks;
}

const full = scopes[0], tests = testsIn(full), variance = sample.planned_variance;
const needed = tasksNeeded(sample.planned_gap_difference, variance, tests);
const planned = sample.tasks_with_problems_per_language, controls = sample.control_tasks_per_language;
const halfWidth = (v) => critical(tests, planned) * standardError(v, planned);
const floor = protocol.reachability.hook_gap_rate_floor, smallest = -protocol.claims.quality_all.smallest_effect;
const plainMargin = protocol.equal_quality_margin - tCritical(alpha / 2, degrees(planned)) * standardError(variance, planned);
const mismatches = [
  ["tasks with problems per language", planned, needed],
  ["controls per language", controls, controlsFor(needed)],
  ["tests", Number(protocol.multiplicity.match(/over (\d+)/)[1]), tests],
  ["interval half-width", protocol.reachability.interval_half_width, halfWidth(variance), 0.005],
  ["inside half-width", protocol.reachability.inside_half_width, halfWidth(sample.planned_inside_variance), 0.005],
  ["blind gap rate that supports A", protocol.reachability.supported_in_A_needs_blind_gap_rate_at_least, floor + halfWidth(variance), 0.005],
  ["blind gap rate that refutes A", protocol.reachability.refuted_in_A_when_blind_gap_rate_below, floor + smallest - halfWidth(variance), 0.005],
  ["no worse, difference", protocol.reachability.no_worse_needs_difference_above, -plainMargin, 0.005],
  ["no worse at equality", protocol.reachability.no_worse_reached_at_true_equality, noWorse(0, variance, planned), 0.01],
].filter(([, stated, derived, tolerance = 0]) => Math.abs(stated - derived) > tolerance);

if (process.argv.includes("--check")) {
  for (const [name, stated, derived] of mismatches) console.error(`${name}: protocol says ${stated}, the inputs give ${derived}`);
  process.exit(mismatches.length ? 1 : 0);
}

const f2 = (x) => x.toFixed(2), pct = (x) => `${Math.round(100 * x)}%`, n0 = (x) => x.toLocaleString("en-US");
const weeks = (runs) => (runs / invocations.assumed_per_week).toFixed(1);
const table = (head, rows) => [head, head.map(() => "---"), ...rows].map((r) => `| ${r.join(" | ")} |`).join("\n");
const blocks = planned + controls, confirmatory = 2 * blocks * all, totalRuns = runsFor(full, planned);
const pilotRuns = overhead(full) - labellerRuns(full);

const requirement = (scope, difference) => {
  const tasks = tasksNeeded(difference, variance, testsIn(scope)), runs = runsFor(scope, tasks);
  return `${n0(runs)} (${tasks} + ${controlsFor(tasks)})`;
};
const budgets = [500, 1000, 1500, 2000, 3000, 5000];
const cell = (scope, budget) => {
  const tasks = tasksWithin(scope, budget);
  if (tasks < 20) return "too few";
  const d = detectable(variance, tasks, testsIn(scope));
  if (d <= sample.planned_gap_difference + 1e-9) return `**${f2(d)}**`;
  return d < 0.255 ? f2(d) : `(${f2(d)})`;
};

console.log(`# Sample size and run budgets

Printed by \`sample-size.mjs\` from \`protocol.draft.json\`. Do not edit it by hand. A run is one \`claude -p\` process.

## Does the planned size follow from the inputs?

${table(["Step", "Value"], [
  ["Tests", `${tests}, so each interval is at 1 − ${alpha}/${tests}`],
  ["Clusters, at least", `${clusters(planned)} (${planned / 2} generated programs and ${Math.ceil(planned / 2 / sample.max_commits_per_repository)} repositories), so t = ${critical(tests, planned).toFixed(3)} on ${degrees(planned)} degrees of freedom`],
  [`Tasks with problems for ${pct(sample.power)} power at a difference of ${f2(sample.planned_gap_difference)}`, `${needed} per language`],
  ["Controls, one task in four", `${controls} per language`],
  ["Blocks", `${blocks} per language, ${2 * blocks} in all`],
  ["Runs in a block", `${all}: ${Object.entries(perBlock).map(([k, v]) => `${k} ${v}`).join(", ")}`],
  ["Confirmatory runs", `${2 * blocks} × ${all} = ${n0(confirmatory)}`],
  ["Pilot", `${n0(pilotRuns)} runs`],
  ["Labellers", `${labellerRuns(full)} runs`],
  ["**Total**", `**${n0(totalRuns)} runs**, ${weeks(totalRuns)} weeks at an assumed ${invocations.assumed_per_week} a week`],
])}

Reruns after a usage limit or a harness error come on top. They are not estimated.

At this size:

- Power for a difference of ${f2(sample.planned_gap_difference)} is ${pct(power(sample.planned_gap_difference, variance, planned, tests))}. If one block in ten gives no usable pair, it is ${pct(power(sample.planned_gap_difference, variance, 2 * Math.floor(planned * 0.45), tests))}.
- Power for inside problems alone, at a difference of ${f2(sample.planned_inside_difference)}, is ${pct(power(sample.planned_inside_difference, sample.planned_inside_variance, planned, tests))}.
- "No worse", which a cost claim also needs, is reached ${pct(noWorse(0, variance, planned))} of the time when the two methods are truly equal, and ${pct(noWorse(-0.1, variance, planned))} when Coach misses 0.10 less. To reach it ${pct(sample.power)} of the time at equality takes ${(() => { let t = 100; while (noWorse(0, variance, t) < sample.power) t += 2; return t; })()} tasks with problems per language.

## Runs needed for each scope

Pilot and labellers included. In brackets: tasks with problems plus controls, per language.

${table(["Scope", "Tests", "Runs in a block", "Detects 0.20", "Detects 0.25", "Detects 0.30"],
  scopes.map((s) => [s.name, testsIn(s), s.runs, ...[0.2, 0.25, 0.3].map((d) => requirement(s, d))]))}

The same columns size a refutation. The claim is refuted when the interval excludes a gap rate ${f2(smallest)} lower than the blind review's, so a true gap rate 0.10, 0.15 or 0.20 *higher* than the blind review's needs the runs under 0.20, 0.25 and 0.30.

## What a total budget can detect

The smallest true difference in gap rate, over all problems, that is found with ${pct(sample.power)} power. **Bold** is as good as the plan. Plain is good enough for the fallback of 0.25. In brackets is underpowered, so that scope gets estimates and no verdict of "supported".

${table(["Scope", ...budgets.map((b) => `${n0(b)} runs`)], scopes.map((s) => [s.name, ...budgets.map((b) => cell(s, b))]))}

## The other claims, at those budgets

For the best scope that each budget can carry at 0.25 or better, keeping as many experiments as possible.

${table(["Total runs", "Scope", "Tasks per language", "All problems", "Inside only (needs 0.30)", "Cost ratio detected (needs 0.50)", "No worse, if truly equal"],
  budgets.map((budget) => {
    const scope = [...scopes].sort((a, b) => b.languages * b.modes - a.languages * a.modes || b.runs - a.runs)
      .find((s) => { const t = tasksWithin(s, budget); return t >= 20 && detectable(variance, t, testsIn(s)) < 0.255; });
    if (!scope) return [n0(budget), "None: estimates only", "", "", "", "", ""];
    const tasks = tasksWithin(scope, budget), t = testsIn(scope), inside = detectable(sample.planned_inside_variance, tasks, t);
    return [n0(budget), scope.name, `${tasks} + ${controlsFor(tasks)}`, f2(detectable(variance, tasks, t)),
      `${f2(inside)}${inside < 0.305 ? "" : ", underpowered"}`, f2(detectableRatio(tasks + controlsFor(tasks), t)), pct(noWorse(0, variance, tasks))];
  }))}

The cost figures rest on a guess, a standard deviation of ${sample.planned_cost_log_sd} on the log scale. The variances are planning values. The pilot replaces all three.`);
