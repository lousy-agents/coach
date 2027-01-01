// Prints interval-check.md: how often the study's intervals hold the true value, in invented worlds where that value is known.
// Rerun: node interval-check.mjs | diff - interval-check.md
import { readFileSync } from "node:fs";

const { alpha_two_sided: alpha, claims, sample } = JSON.parse(readFileSync(new URL("./protocol.draft.json", import.meta.url), "utf8"));
const repeats = 40_000;
const levels = [1 - alpha / Object.keys(claims).length, 1 - alpha];

function generator(seed) {
  return () => {
    seed = (seed + 0x6d2b79f5) | 0;
    let t = Math.imul(seed ^ (seed >>> 15), 1 | seed);
    t = (t + Math.imul(t ^ (t >>> 7), 61 | t)) ^ t;
    return ((t ^ (t >>> 14)) >>> 0) / 2 ** 32;
  };
}
const random = generator(20261231);
const normal = () => Math.sqrt(-2 * Math.log(1 - random())) * Math.cos(2 * Math.PI * random());
const mean = (values) => values.reduce((a, b) => a + b, 0) / values.length;

// Share of Student's t inside ±t, by Simpson's rule. The constant cancels against the far limit.
function inside(t, df) {
  const area = (to, steps = 4000, h = to / steps) => {
    let total = 0;
    for (let i = 0; i <= steps; i++) total += (i === 0 || i === steps ? 1 : i % 2 ? 4 : 2) * (1 + (i * h) ** 2 / df) ** (-(df + 1) / 2);
    return (total * h) / 3;
  };
  return area(t) / area(200, 40_000);
}
function critical(level, df) {
  let low = 0, high = 100;
  for (let i = 0; i < 40; i++) { const mid = (low + high) / 2; if (inside(mid, df) < level) low = mid; else high = mid; }
  return low;
}

const spread = (values) => { const m = mean(values); return Math.sqrt(values.reduce((a, v) => a + (v - m) ** 2, 0) / (values.length - 1) / values.length); };
const gap = {
  estimate(x) { const d = x.map(([a, b]) => a - b); return [mean(d), Math.max(spread(d), 0.25 / x.length)]; },
  truth: (a, b) => a - b,
};
const cost = {
  estimate(x) { const a = mean(x.map((v) => v[0])), b = mean(x.map((v) => v[1])); return [Math.log(a / b), spread(x.map(([p, q]) => p / a - q / b))]; },
  truth: (a, b) => Math.log(a / b),
};

const share = (logit) => 1 / (1 + Math.exp(-logit));
// Two problems of each kind a task. `found` gives the chance that Coach and the blind review name one, at a task's difficulty.
const missed = (found) => () => {
  const task = 0.6 * normal(), one = [0, 0];
  for (let k = 0; k < 4; k++) found(k < 2, task).forEach((chance, i) => { if (random() >= chance) one[i] += 0.25; });
  return one;
};
const lognormal = (coach, blind) => () => [Math.exp(coach * normal()), 1.5 * Math.exp(blind * normal())];

const missedTasks = sample.tasks_with_problems_per_language, costTasks = sample.tasks_per_language;
const worlds = [
  ["Missed problems: Coach finds 90% of its own kind and no others, blind about 70% of all", missedTasks, gap, missed((own, task) => [own ? 0.9 : 0, share(0.8 + task)])],
  ["Missed problems: Coach finds 97% of its own kind and no others, blind about 90% of all", missedTasks, gap, missed((own, task) => [own ? 0.97 : 0, share(2.2 + task)])],
  ["Missed problems: both find about two in three", missedTasks, gap, missed((own, task) => [share((own ? 1.4 : 0) + task), share(0.7 + task)])],
  ["Time or tokens: both vary alike, log spread 0.57", costTasks, cost, lognormal(0.57, 0.57)],
  ["Time or tokens: Coach steady at 0.1, blind review varies by 0.8", costTasks, cost, lognormal(0.1, 0.8)],
  ["Time or tokens: Coach steady at 0.1, blind review varies by 1.2", costTasks, cost, lognormal(0.1, 1.2)],
  ["Time or tokens: Coach varies by 0.8, blind review steady at 0.1", costTasks, cost, lognormal(0.8, 0.1)],
  ["Time or tokens: Coach costs much in one task in five and almost nothing otherwise", costTasks, cost, () => [(random() < 0.2 ? 1 : 0.05) * Math.exp(0.3 * normal()), 1.5 * Math.exp(0.5 * normal())]],
];

const percent = (x) => `${(100 * x).toFixed(1)}%`;
const rows = worlds.map(([name, tasks, metric, draw]) => {
  let a = 0, b = 0;
  const many = 2_000_000;
  for (let i = 0; i < many; i++) { const [p, q] = draw(); a += p; b += q; }
  const truth = metric.truth(a / many, b / many), limits = levels.map((level) => critical(level, tasks - 1));
  const holds = [0, 0]; let low = 0, high = 0;
  for (let i = 0; i < repeats; i++) {
    const [estimate, error] = metric.estimate(Array.from({ length: tasks }, draw)), off = (estimate - truth) / error;
    limits.forEach((limit, k) => { if (Math.abs(off) <= limit) holds[k]++; });
    if (off < -limits[0]) low++;
    if (off > limits[0]) high++;
  }
  return [name, tasks, ...holds.map((n) => percent(n / repeats)), percent(low / repeats), percent(high / repeats)];
});

const head = ["Invented world", "Tasks", `Corrected (aim ${percent(levels[0])})`, `Plain (aim ${percent(levels[1])})`, "Corrected range wholly too low, in Coach's favour", "Wholly too high, against Coach"];
console.log(`# How often the intervals are right

Printed by \`interval-check.mjs\`, with ${repeats.toLocaleString("en-US")} invented studies per row and a fixed seed. Nothing here comes from a run of an agent. The worlds are guesses about what the study could meet, not predictions.

${[head, head.map(() => "---"), ...rows].map((row) => `| ${row.join(" | ")} |`).join("\n")}

With ${missedTasks} to ${costTasks} tasks the intervals are approximate. They are weakest where the time or tokens of one method vary much more than the other's. Few tasks then seldom include a very expensive one, so that method looks cheaper than it is. The error favors whichever method varies more, and that can be Coach: a hook that is usually quiet and sometimes sets off a lot of work is such a case. The report therefore prints every task's values.`);
