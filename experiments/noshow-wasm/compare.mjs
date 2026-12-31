// Compares native noshow with noshow.wasm on every tree. Usage: node compare.mjs <native> <wasm> <cases>
import { execFile } from "node:child_process";
import fs from "node:fs";
import os from "node:os";
import path from "node:path";
import { fileURLToPath } from "node:url";
import { buildTrees } from "./trees.mjs";

const [native, wasm, casesDir] = process.argv.slice(2).map((p) => path.resolve(p));
const windows = process.platform === "win32";
const wasiScript = fileURLToPath(new URL("./wasi.mjs", import.meta.url));
const base = fs.realpathSync.native(fs.mkdtempSync(path.join(process.env.RUNNER_TEMP ?? os.tmpdir(), "t-")));
const trees = buildTrees(base, casesDir);

const run = (command, args, env = {}) =>
    new Promise((resolve) => {
        execFile(command, args, { env: { ...process.env, ...env }, timeout: 60000, maxBuffer: 1 << 28 }, (error, stdout, stderr) => {
            resolve({ status: error ? (error.code ?? error.signal) : 0, stdout, stderr });
        });
    });
const runWasm = (dir, env) => run(process.execPath, ["--no-warnings", wasiScript, wasm, dir], env);

function digest(result) {
    if (result.status !== 0) {
        return { status: result.status, error: result.stderr.split("\n").find((l) => /rror|denied|open:|run:/.test(l))?.slice(0, 160) };
    }
    const report = JSON.parse(result.stdout);
    return {
        complete: report.complete,
        findings: report.findings.map((f) => `${f.rule_id.replace("noshow/", "")} ${f.path} ${f.subject?.text ?? ""}`),
        notices: report.notices.map((n) => `${n.code} ${n.path ?? ""} ${n.detail?.reason ?? ""}`.trim()),
        files: report.facts.files,
        edges: report.facts.edges.map((e) => `${e.from}>${e.to?.path ?? e.to ?? ""} ${e.status ?? ""}`),
    };
}

function differences(a, b) {
    const out = {};
    for (const key of new Set([...Object.keys(a), ...Object.keys(b)])) {
        const x = a[key];
        const y = b[key];
        if (JSON.stringify(x) === JSON.stringify(y)) continue;
        out[key] = Array.isArray(x) && Array.isArray(y)
            ? { nativeOnly: x.filter((v) => !y.includes(v)).slice(0, 6), wasmOnly: y.filter((v) => !x.includes(v)).slice(0, 6) }
            : { native: x, wasm: y };
    }
    return out;
}

const variants = [["wasm", {}], ["wasm+readdir", { NOSHOW_READDIR_SHIM: "1" }]];
if (windows) {
    variants.push(["wasm+readdir+hostfix", { NOSHOW_READDIR_SHIM: "1", NOSHOW_HOST_WINDOWS: "1" }]);
}

const results = [];
let next = 0;
await Promise.all(Array.from({ length: 4 }, async () => {
    while (next < trees.length) {
        const tree = trees[next++];
        const n = await run(native, [tree.root]);
        const entry = { name: tree.name, problems: tree.problems, native: n, variants: {} };
        const all = tree.unpatched
            ? [...variants, ["wasm-unpatched", { NOSHOW_UNPATCHED: "1", NOSHOW_READDIR_SHIM: "1" }]]
            : variants;
        for (const [label, env] of all) {
            entry.variants[label] = await runWasm(tree.root, env);
        }
        results.push(entry);
    }
}));
results.sort((a, b) => a.name.localeCompare(b.name));

const lines = [`platform ${process.platform}-${process.arch} node ${process.version} trees ${results.length}`];
for (const label of [...variants.map((v) => v[0]), "wasm-unpatched"]) {
    const compared = results.filter((r) => r.variants[label]);
    const differing = compared.filter((r) => r.variants[label].status !== r.native.status || r.variants[label].stdout !== r.native.stdout);
    lines.push(`== ${label}: ${differing.length} of ${compared.length} differ`);
    for (const r of differing.slice(0, label === "wasm" ? 3 : 40)) {
        const delta = differences(digest(r.native), digest(r.variants[label]));
        const text = Object.keys(delta).length ? JSON.stringify(delta) : "same digest, other bytes differ";
        lines.push(`${r.name}: ${text.slice(0, 600)}`);
    }
}
lines.push("== native result on the hand-built trees");
for (const r of results.filter((r) => !r.name.startsWith("conf-"))) {
    const d = digest(r.native);
    delete d.files;
    delete d.edges;
    lines.push(`${r.name}: ${JSON.stringify(d).slice(0, 300)}${r.problems.length ? ` [setup ${r.problems.join("; ")}]` : ""}`);
}
const failedSetup = results.filter((r) => r.name.startsWith("conf-") && r.problems.length);
lines.push(`== conformance trees the platform could not build fully: ${failedSetup.length}`);
for (const r of failedSetup) lines.push(`${r.name}: ${r.problems.slice(0, 2).join("; ")}`);
const leaked = results.filter((r) => [r.native, ...Object.values(r.variants)].some((v) => v.stdout.includes("secret-marker")));
lines.push(`== trees whose report quotes text from outside the tree: ${leaked.map((r) => r.name).join(", ") || "none"}`);

const big = path.join(base, "big");
for (let i = 0; i < 5000; i++) {
    const dir = path.join(big, `m${Math.floor(i / 50)}`);
    if (i % 50 === 0) fs.mkdirSync(dir, { recursive: true });
    fs.writeFileSync(path.join(dir, `f${i}.ts`), "export {};\n");
}
fs.writeFileSync(path.join(big, "CLAUDE.md"), "@gone.md\n");
for (const [label, action] of [["native child", () => run(native, [big])], ["wasm child", () => runWasm(big, windows ? { NOSHOW_READDIR_SHIM: "1", NOSHOW_HOST_WINDOWS: "1" } : {})]]) {
    const times = [];
    for (let i = 0; i < 11; i++) {
        const start = performance.now();
        await action();
        times.push(performance.now() - start);
    }
    times.shift();
    times.sort((a, b) => a - b);
    lines.push(`5000 files, ${label}: p50 ${times[5].toFixed(0)} ms, max ${times[9].toFixed(0)} ms`);
}

const report = lines.join("\n");
console.log(report);
// Annotations can be read through the API where job logs can't.
for (let at = 0, part = 1; at < report.length; at += 3500, part++) {
    const chunk = report.slice(at, at + 3500).replaceAll("%", "%25").replaceAll("\r", "%0D").replaceAll("\n", "%0A");
    if (part <= 10) console.log(`::notice title=compare ${process.platform}-${process.arch} node${process.versions.node.split(".")[0]} part ${part}::${chunk}`);
}
