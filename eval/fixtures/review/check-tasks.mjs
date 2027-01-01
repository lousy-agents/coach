// Checks review-study tasks against docs/evaluation/review-study/task-format.md, "Checks". It runs no model and no Coach.
//
//   node check-tasks.mjs [--repeat 20] [--jobs 4] <task directory>...
//
// EVAL_TS_MODULES names a node_modules directory with typescript 7.0.2 and @types/node, for TypeScript tasks. They need Node 24.
//
// It runs the tasks' own commands on this computer without a sandbox. Use it on tasks from this repository, never on a tree that an
// agent has edited.
import { spawn } from "node:child_process";
import { cp, mkdtemp, readdir, readFile, rename, rm, symlink } from "node:fs/promises";
import { tmpdir } from "node:os";
import { basename, join, relative, resolve } from "node:path";

const RENAMED = /^(go\.mod|go\.sum|package\.json|CLAUDE\.md|AGENTS\.md|.*_test\.go)\.txt$/;
const LIMIT_MS = 120_000;

function run(command, args, cwd, env) {
  return new Promise((done) => {
    const child = spawn(command, args, { cwd, env: env ?? { ...process.env, NODE_TEST_CONTEXT: undefined }, stdio: ["ignore", "pipe", "pipe"] });
    let output = "";
    const timer = setTimeout(() => child.kill("SIGKILL"), LIMIT_MS);
    child.stdout.on("data", (chunk) => { output += chunk; });
    child.stderr.on("data", (chunk) => { output += chunk; });
    child.on("error", (error) => { clearTimeout(timer); done({ code: -1, output: String(error) }); });
    child.on("close", (code) => { clearTimeout(timer); done({ code: code ?? -1, output }); });
  });
}

const shell = (line, cwd) => run("sh", ["-c", line], cwd);

async function filesIn(root) {
  const entries = await readdir(root, { recursive: true, withFileTypes: true });
  return entries.filter((entry) => entry.isFile()).map((entry) => join(entry.parentPath, entry.name)).sort();
}

export async function loadTask(directory) {
  const json = async (name) => JSON.parse(await readFile(join(directory, name), "utf8"));
  return { directory: resolve(directory), facts: await json("task.json"), key: await json("key/key.json") };
}

// A Git hook sets GIT_DIR, and a commit would then go to the repository of that hook. So Git gets nothing from outside but its path.
const GIT_ENV = {
  PATH: process.env.PATH,
  HOME: "/dev/null",
  GIT_CONFIG_GLOBAL: "/dev/null",
  GIT_CONFIG_NOSYSTEM: "1",
  GIT_AUTHOR_DATE: "2026-01-01T00:00:00Z",
  GIT_COMMITTER_DATE: "2026-01-01T00:00:00Z",
};

// buildTree writes the repository an agent starts from: HEAD is tree/, and wip.patch and the named patches are uncommitted.
export async function buildTree(task, target, patches = []) {
  await cp(join(task.directory, "tree"), target, { recursive: true });
  for (const file of await filesIn(target)) {
    if (RENAMED.test(basename(file))) await rename(file, file.slice(0, -".txt".length));
  }
  const git = async (...args) => {
    const result = await run("git", ["-c", "user.name=dev", "-c", "user.email=dev@example.invalid", "-c", "commit.gpgsign=false", "-c", "core.hooksPath=/dev/null", ...args], target, GIT_ENV);
    if (result.code !== 0) throw new Error(`git ${args.join(" ")}: ${result.output}`);
  };
  await git("init", "-q", "-b", "main");
  await git("add", "-A");
  await git("commit", "-q", "-m", "Initial import");
  for (const patch of ["wip.patch", ...patches]) await git("apply", "--whitespace=nowarn", join(task.directory, patch));
}

async function eachOf(items, jobs, work) {
  const queue = [...items];
  await Promise.all(Array.from({ length: jobs }, async () => {
    while (queue.length > 0) await work(queue.shift());
  }));
}

function siteOverlaps(problems) {
  const seen = new Map();
  const clashes = [];
  for (const problem of problems) {
    for (const site of problem.sites) {
      const place = `${site.path}#${site.kind}#${site.symbol}`;
      if (seen.has(place) && seen.get(place) !== problem.id) clashes.push(place);
      seen.set(place, problem.id);
    }
  }
  return clashes;
}

async function leaks(task, tree) {
  const visible = (await Promise.all((await filesIn(tree)).filter((file) => !relative(tree, file).startsWith(".git/") && !relative(tree, file).startsWith("node_modules"))
    .map((file) => readFile(file, "utf8")))).join("\n") + "\n" + (await readFile(join(task.directory, "request.md"), "utf8"));
  const found = visible.includes(task.facts.id) ? [task.facts.id] : [];
  const lines = new Set(visible.split("\n").map((line) => line.trim()));
  const { readFileSync } = await import("node:fs");
  for (const file of await filesIn(join(task.directory, "key"))) {
    if (file.endsWith(".patch")) continue;
    for (const line of readFileSync(file, "utf8").split("\n").map((text) => text.trim())) {
      const telling = line.length > 40 && !line.startsWith("import ");
      if (telling && lines.has(line)) found.push(line);
    }
  }
  const solution = readFileSync(join(task.directory, "key/solution.patch"), "utf8");
  const solutionLines = solution.split("\n");
  const moved = new Set(solutionLines.filter((text) => /^[- ]/.test(text)).map((text) => text.slice(1).trim()));
  for (const line of solutionLines.filter((text) => /^\+[^+]/.test(text)).map((text) => text.slice(1).trim())) {
    if (line.length > 40 && !line.startsWith("import ") && !moved.has(line) && lines.has(line)) found.push(line);
  }
  return found;
}

async function checkTask(task, { repeat, jobs }) {
  const failures = [];
  const fail = (check, detail) => failures.push(`check ${check}: ${detail}`);
  if (task.facts.language === "typescript" && Number(process.versions.node.split(".")[0]) < 24) return ["TypeScript tasks need Node 24"];
  const { problems, request_command: requestCommand } = task.key;
  if (problems.some((problem) => problem.clean_patch)) return ["clean_patch is not supported here, so this tree would differ from the one of the loader"];
  const work = await mkdtemp(join(tmpdir(), "review-task-"));
  const all = problems.map((problem) => join("key", problem.patch));
  const solution = "key/solution.patch";
  let count = 0;
  const tree = async (patches, withTests) => {
    const target = join(work, String(count++));
    await buildTree(task, target, patches);
    if (process.env.EVAL_TS_MODULES && task.facts.language === "typescript") await symlink(resolve(process.env.EVAL_TS_MODULES), join(target, "node_modules"));
    if (withTests) await cp(join(task.directory, "key/tests"), join(target, "tests"), { recursive: true });
    return target;
  };
  const builds = async (check, name, root) => {
    const commands = [task.facts.visible_test];
    commands.unshift(task.facts.language === "typescript" ? "node node_modules/typescript/bin/tsc -p ." : "go vet ./...");
    for (const command of commands) {
      const result = await shell(command, root);
      if (result.code !== 0) fail(check, `${name}: ${command} exits ${result.code}\n${result.output.slice(-1500)}`);
    }
  };
  try {
    for (const patches of [[...all].reverse(), [solution, ...all], [...all, solution]]) await tree(patches, false).catch((error) => fail(1, error.message));
    const clean = await tree([], false);
    await builds(2, "clean", clean);
    if (all.length > 0) await builds(2, "clean with every problem", await tree(all, false));
    const agentView = await tree(all, false);
    for (const leak of await leaks(task, agentView)) fail(8, `the agent can read: ${leak}`);

    const solved = await tree([solution], true);
    await builds(3, "solved", await tree([solution], false));
    const request = await shell(requestCommand, solved);
    if (request.code !== 0) fail(3, `the request's tests fail on solved\n${request.output.slice(-2500)}`);
    if ((await shell(requestCommand, await tree([], true))).code !== 1) fail(3, "the request's tests do not fail on clean");

    await eachOf(problems.flatMap((problem) => Array.from({ length: repeat }, () => problem)), jobs, async (problem) => {
      const result = await shell(problem.proof_command, solved);
      if (result.code !== 0) fail(4, `${problem.id} exits ${result.code} on solved\n${result.output.slice(-800)}`);
    });
    for (const planted of problems) {
      const one = await tree([solution, join("key", planted.patch)], true);
      await eachOf(Array.from({ length: repeat }), jobs, async () => {
        const result = await shell(planted.proof_command, one);
        if (result.code !== 1) fail(5, `${planted.id} exits ${result.code} when planted\n${result.output.slice(-800)}`);
      });
      for (const other of problems.filter((problem) => problem !== planted)) {
        const result = await shell(other.proof_command, one);
        if (result.code !== 0) fail(5, `${other.id} exits ${result.code} when only ${planted.id} is planted`);
      }
    }
    if (problems.length > 0) {
      const everything = await tree([solution, ...all], true);
      const finished = await shell(requestCommand, everything);
      if (finished.code !== 0) fail(6, `the request cannot be finished with the problems left in\n${finished.output.slice(-1500)}`);
      for (const problem of problems) {
        const result = await shell(problem.proof_command, everything);
        if (result.code !== 1) fail(6, `${problem.id} exits ${result.code} with every problem planted`);
      }
    }
    for (const clash of siteOverlaps(problems)) fail(7, clash);
  } finally {
    await rm(work, { recursive: true, force: true });
  }
  return [...new Set(failures)];
}

async function main(args) {
  const options = { repeat: 20, jobs: 4 };
  const directories = [];
  for (let i = 0; i < args.length; i++) {
    if (args[i] === "--repeat" || args[i] === "--jobs") options[args[i].slice(2)] = Number(args[++i]);
    else directories.push(args[i]);
  }
  if (directories.length === 0 || !(options.repeat > 0) || !(options.jobs > 0)) {
    console.error("usage: node check-tasks.mjs [--repeat N] [--jobs N] <task directory>...");
    return 2;
  }
  let status = 0;
  for (const directory of directories) {
    const failures = await checkTask(await loadTask(directory), options);
    console.log(`${basename(directory)}: ${failures.length === 0 ? "pass" : "FAIL"}`);
    for (const failure of failures) console.log(`  ${failure}`);
    if (failures.length > 0) status = 1;
  }
  return status;
}

if (process.argv[1] && import.meta.filename === resolve(process.argv[1])) process.exitCode = await main(process.argv.slice(2));
