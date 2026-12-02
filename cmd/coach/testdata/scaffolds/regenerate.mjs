// Regenerates, or checks, the committed scaffolds next to this file: the create-vite ones (#628) and the create-next-app one
// (#1132).
//
//   node regenerate.mjs write   regenerate every scaffold named in scaffolds.json, replacing project/ and manifest.json
//   node regenerate.mjs write|check <text>   only the scaffolds whose directory name contains <text>
//   node regenerate.mjs check   regenerate into a temporary directory and compare with the committed project/;
//                               exit 1 on any byte difference, 2 when the generator could not run
//
// It needs the network and a local npm, so it is a developer task, never a CI one. node_modules is not part of a scaffold.
import { execFileSync } from "node:child_process";
import { cpSync, existsSync, mkdirSync, mkdtempSync, readFileSync, readdirSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { dirname, join, relative } from "node:path";
import { fileURLToPath } from "node:url";

const here = dirname(fileURLToPath(import.meta.url));
const registry = JSON.parse(readFileSync(join(here, "scaffolds.json"), "utf8"));

const mode = process.argv[2];
if (mode !== "write" && mode !== "check") {
  console.error("usage: node regenerate.mjs write|check");
  process.exit(2);
}

// Each scaffold is one generator run: where it is committed, the command that makes it, and the manifest fields it adds.
// support ("supported" or "unsupported", the latter with a reason) is the registry's statement of whether Coach supports the
// scaffold; it is written into the manifest, and check fails when the committed manifest says otherwise.
function scaffoldsOf(registry) {
  const vite = registry.scaffolds.map(({ template, support, reason }) => ({
    support,
    reason,
    name: `create-vite-${registry.create_vite}-${template}`,
    generator: "create-vite",
    version: registry.create_vite,
    template,
    command: ["npm", "create", `vite@${registry.create_vite}`, "app", "--", "--template", template, "--no-interactive"],
  }));
  const next = (registry.next_scaffolds ?? []).map(({ template, support, reason }) => ({
    support,
    reason,
    name: `create-next-app-${registry.create_next_app}-${template}`,
    generator: "create-next-app",
    version: registry.create_next_app,
    template,
    // The App Router with TypeScript, Tailwind and ESLint, no src directory, and the default @/* alias: create-next-app's
    // own defaults, spelled out so a change of its defaults cannot change the fixture without a change here.
    command: ["npx", "--yes", `create-next-app@${registry.create_next_app}`, "app", "--ts", "--tailwind", "--eslint", "--app", "--no-src-dir", "--import-alias", "@/*", "--use-npm", "--skip-install", "--disable-git", "--yes"],
  }));
  const reactRouter = (registry.react_router_scaffolds ?? []).map(({ template, support, reason }) => ({
    support,
    reason,
    name: `create-react-router-${registry.create_react_router}-${template}`,
    generator: "create-react-router",
    version: registry.create_react_router,
    template,
    command: ["npx", "--yes", `create-react-router@${registry.create_react_router}`, "app", "--no-install", "--no-git-init", "--yes"],
    // The scaffold's routes import ./+types/*, which only `react-router typegen` writes, under .react-router/types, a directory
    // the scaffold's own .gitignore hides. Typegen needs the install, so the install's node_modules and lockfile are not kept.
    after: [["npm", "install", "--ignore-scripts", "--no-audit", "--no-fund"], ["npx", "react-router", "typegen"]],
    discard: ["node_modules", "package-lock.json"],
  }));
  return [...vite, ...next, ...reactRouter];
}

function generate(scaffold, into) {
  const [program, ...args] = scaffold.command;
  try {
    execFileSync(program, args, { cwd: into, stdio: ["ignore", "pipe", "pipe"], env: { ...process.env, CI: "1" } });
  } catch (error) {
    console.error(`${scaffold.command.join(" ")} failed: ${error.stderr?.toString() ?? error.message}`);
    process.exit(2);
  }
  const project = join(into, "app");
  for (const [afterProgram, ...afterArgs] of scaffold.after ?? []) {
    try {
      execFileSync(afterProgram, afterArgs, { cwd: project, stdio: ["ignore", "pipe", "pipe"], env: { ...process.env, CI: "1" } });
    } catch (error) {
      console.error(`${[afterProgram, ...afterArgs].join(" ")} failed: ${error.stderr?.toString() ?? error.message}`);
      process.exit(2);
    }
  }
  for (const name of scaffold.discard ?? []) rmSync(join(project, name), { recursive: true, force: true });
  return project;
}

function filesOf(root) {
  const found = [];
  const walk = (directory) => {
    for (const entry of readdirSync(directory, { withFileTypes: true })) {
      if (entry.name === "node_modules") continue;
      const path = join(directory, entry.name);
      if (entry.isDirectory()) walk(path);
      else found.push(relative(root, path));
    }
  };
  walk(root);
  return found.sort();
}

function differences(generated, committed) {
  const left = new Set(filesOf(generated));
  const right = new Set(existsSync(committed) ? filesOf(committed) : []);
  const problems = [];
  for (const file of left) {
    if (!right.has(file)) problems.push(`missing from the fixture: ${file}`);
    else if (!readFileSync(join(generated, file)).equals(readFileSync(join(committed, file)))) problems.push(`differs: ${file}`);
  }
  for (const file of right) if (!left.has(file)) problems.push(`not generated: ${file}`);
  return problems;
}

// The committed manifest must carry the registry's support mark: a missing or different one is a problem, as a byte difference is.
function supportProblems(scaffold, directory) {
  const manifestPath = join(directory, "manifest.json");
  if (!existsSync(manifestPath)) return ["manifest.json is missing"];
  const manifest = JSON.parse(readFileSync(manifestPath, "utf8"));
  const problems = [];
  if (scaffold.support !== "supported" && scaffold.support !== "unsupported") problems.push(`scaffolds.json marks support ${JSON.stringify(scaffold.support)}, not "supported" or "unsupported"`);
  if (scaffold.support === "unsupported" && !(scaffold.reason ?? "").trim()) problems.push("an unsupported scaffold needs a reason in scaffolds.json");
  if (scaffold.support === "supported" && scaffold.reason) problems.push("a scaffold is supported, but scaffolds.json gives it a reason");
  if (manifest.support !== scaffold.support) problems.push(`manifest support is ${JSON.stringify(manifest.support)}, scaffolds.json says ${JSON.stringify(scaffold.support)}`);
  if ((manifest.reason ?? "") !== (scaffold.reason ?? "")) problems.push("manifest reason differs from scaffolds.json");
  return problems;
}

let failed = false;
for (const scaffold of scaffoldsOf(registry).filter((candidate) => candidate.name.includes(process.argv[3] ?? ""))) {
  const directory = join(here, scaffold.name);
  const scratch = mkdtempSync(join(tmpdir(), "scaffold-"));
  try {
    const generated = generate(scaffold, scratch);
    if (mode === "check") {
      const problems = [...differences(generated, join(directory, "project")), ...supportProblems(scaffold, directory)];
      if (problems.length > 0) {
        failed = true;
        console.error(`${scaffold.name}:\n  ${problems.join("\n  ")}`);
      } else {
        console.log(`${scaffold.name}: identical`);
      }
      continue;
    }
    rmSync(join(directory, "project"), { recursive: true, force: true });
    mkdirSync(directory, { recursive: true });
    cpSync(generated, join(directory, "project"), { recursive: true, filter: (source) => !source.split("/").includes("node_modules") });
    const manifest = {
      generator: scaffold.generator,
      version: scaffold.version,
      template: scaffold.template,
      command: [...scaffold.command, ...(scaffold.after ?? []).flatMap((step) => ["&&", ...step])].join(" ").replace("@/*", '"@/*"'),
      ...(scaffold.after ? { typegen: "dev-only: regenerate.mjs runs the install and react-router typegen to pin .react-router/types; no scan and no spec runs either" } : {}),
      generated_on: new Date().toISOString().slice(0, 10),
      typescript_range: JSON.parse(readFileSync(join(directory, "project", "package.json"), "utf8")).devDependencies.typescript,
      support: scaffold.support,
      ...(scaffold.reason ? { reason: scaffold.reason } : {}),
    };
    writeFileSync(join(directory, "manifest.json"), `${JSON.stringify(manifest, null, 2)}\n`);
    console.log(`${scaffold.name}: written`);
  } finally {
    rmSync(scratch, { recursive: true, force: true });
  }
}
process.exit(failed ? 1 : 0);
