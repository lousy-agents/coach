// Runs probe.wasm on a small tree, with and without the rights patch. Usage: node probe.mjs <wasm> <wasi.mjs>
import { spawnSync } from "node:child_process";
import fs from "node:fs";
import os from "node:os";
import path from "node:path";

const root = fs.realpathSync.native(fs.mkdtempSync(path.join(process.env.RUNNER_TEMP ?? os.tmpdir(), "p-")));
fs.mkdirSync(path.join(root, "sub"));
fs.writeFileSync(path.join(root, "CLAUDE.md"), "hi\n");
fs.writeFileSync(path.join(root, "sub", "a.md"), "a\n");
for (const [name, target, type] of [["file-link", "sub/a.md", "file"], ["dir-link", "sub", "dir"], ["junction", path.join(root, "sub"), "junction"]]) {
    fs.symlinkSync(target, path.join(root, name), type);
}
const report = [`probe ${process.platform}-${process.arch} ${process.version}`];
for (const [label, env] of [["patched", {}], ["unpatched", { NOSHOW_UNPATCHED: "1" }]]) {
    const r = spawnSync(process.execPath, ["--no-warnings", process.argv[3], process.argv[2], root], {
        env: { ...process.env, ...env, NOSHOW_TRACE: "1" },
        encoding: "utf8",
    });
    report.push(`== ${label} status ${r.status}`, r.stdout, r.stderr.slice(0, 1500));
}
const text = report.join("\n");
console.log(text);
console.log(`::notice title=probe ${process.platform}-${process.arch} node${process.versions.node.split(".")[0]}::${text.slice(0, 3800).replaceAll("%", "%25").replaceAll("\r", "").replaceAll("\n", "%0A")}`);
