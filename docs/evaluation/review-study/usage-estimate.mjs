// Estimated tokens of the comparison, in thousands. Nothing here was measured. An agent sends its whole context again
// at every step, so a process uses steps x first context + growth x steps x (steps - 1) / 2. Most of that is read from
// the cache. The contexts and the growth are guesses from the size of the programs, at four bytes a token.
const told = { author: 25, review: 20, act: 12 };
const tasks = [
  { kind: "Go, written", count: 8, context: 18, growth: 2, share: 1 },
  { kind: "Go, real commits", count: 4, context: 22, growth: 2.8, share: 1 },
  { kind: "TypeScript", count: 12, context: 14, growth: 1.3, share: 0.7 },
];

const used = (steps, context, growth) => steps * context + (growth * steps * (steps - 1)) / 2;

const block = ({ context, growth, share }, factor) => {
  const [author, review, act] = [told.author, told.review, told.act].map((steps) => Math.round(steps * share * factor));
  const session = context + growth * (author - 1);
  return {
    author: used(author, context, growth),
    author_with_hook: used(author + act, context, growth),
    review: used(review, context, growth),
    act: used(act, session, growth),
    review_and_act: used(review + act, session, growth),
  };
};

for (const [name, factor] of [["first budget", 1], ["larger budget", 1.5]]) {
  let total = 0;
  console.log(`\n${name}, if every agent uses all the steps it is told (TypeScript: 70% of them)`);
  for (const task of tasks) {
    const parts = block(task, factor);
    const sum = Object.values(parts).reduce((a, b) => a + b, 0);
    total += sum * (task.count + (task.kind === "Go, real commits" ? 0 : 1));
    console.log(task.kind, Object.fromEntries(Object.entries(parts).map(([role, k]) => [role, Math.round(k)])), "block", Math.round(sum));
  }
  console.log("24 tasks and the two pilot blocks:", Math.round(total / 1000), "million");
}
