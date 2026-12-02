// Regenerates, or checks, the committed create-vite scaffolds next to this file (#628).
//
//   node regenerate.mjs write   regenerate every scaffold named in scaffolds.json, replacing project/ and manifest.json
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

function fixtureName(template) {
  return `create-vite-${registry.create_vite}-${template}`;
}

function generate(template, into) {
  const args = ["create", `vite@${registry.create_vite}`, "app", "--", "--template", template, "--no-interactive"];
  try {
    execFileSync("npm", args, { cwd: into, stdio: ["ignore", "pipe", "pipe"], env: { ...process.env, CI: "1" } });
  } catch (error) {
    console.error(`npm ${args.join(" ")} failed: ${error.stderr?.toString() ?? error.message}`);
    process.exit(2);
  }
  return join(into, "app");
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

let failed = false;
for (const { template } of registry.scaffolds) {
  const directory = join(here, fixtureName(template));
  const scratch = mkdtempSync(join(tmpdir(), "scaffold-"));
  try {
    const generated = generate(template, scratch);
    if (mode === "check") {
      const problems = differences(generated, join(directory, "project"));
      if (problems.length > 0) {
        failed = true;
        console.error(`${fixtureName(template)}:\n  ${problems.join("\n  ")}`);
      } else {
        console.log(`${fixtureName(template)}: identical`);
      }
      continue;
    }
    rmSync(join(directory, "project"), { recursive: true, force: true });
    mkdirSync(directory, { recursive: true });
    cpSync(generated, join(directory, "project"), { recursive: true, filter: (source) => !source.split("/").includes("node_modules") });
    const manifest = {
      generator: "create-vite",
      version: registry.create_vite,
      template,
      command: `npm create vite@${registry.create_vite} app -- --template ${template} --no-interactive`,
      generated_on: new Date().toISOString().slice(0, 10),
      typescript_range: JSON.parse(readFileSync(join(directory, "project", "package.json"), "utf8")).devDependencies.typescript,
    };
    writeFileSync(join(directory, "manifest.json"), `${JSON.stringify(manifest, null, 2)}\n`);
    console.log(`${fixtureName(template)}: written`);
  } finally {
    rmSync(scratch, { recursive: true, force: true });
  }
}
process.exit(failed ? 1 : 0);
