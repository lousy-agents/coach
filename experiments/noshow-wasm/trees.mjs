// Builds the trees to compare. A step the platform refuses is recorded and the tree is still compared.
import { execFileSync } from "node:child_process";
import fs from "node:fs";
import path from "node:path";

const windows = process.platform === "win32";

export function buildTrees(base, casesDir) {
    const trees = [];
    const tree = (name, build, options = {}) => {
        const root = path.join(base, name);
        const problems = [];
        fs.mkdirSync(root, { recursive: true });
        const at = (p) => path.join(root, p);
        const attempt = (what, action) => {
            try {
                action();
            } catch (error) {
                problems.push(`${what}: ${error.code ?? error.message}`);
            }
        };
        const api = {
            root,
            at,
            put: (p, content = "x\n") =>
                attempt(`write ${p}`, () => {
                    fs.mkdirSync(path.dirname(at(p)), { recursive: true });
                    fs.writeFileSync(at(p), content);
                }),
            link: (p, target, type = "file") =>
                attempt(`link ${p}`, () => {
                    fs.mkdirSync(path.dirname(at(p)), { recursive: true });
                    fs.symlinkSync(target, at(p), type);
                }),
            deny: (p) =>
                attempt(`deny ${p}`, () => {
                    if (windows) {
                        execFileSync("icacls", [at(p), "/deny", `${process.env.USERNAME}:(RD)`], { stdio: "ignore" });
                    } else {
                        fs.chmodSync(at(p), 0);
                    }
                }),
            readOnly: (p) => attempt(`read-only ${p}`, () => fs.chmodSync(at(p), 0o444)),
            attempt,
        };
        build(api);
        trees.push({ name, root, problems, ...options });
    };
    const missing = "@gone.md\n";

    tree("link-file", (t) => { t.put("docs/a.md", missing); t.link("CLAUDE.md", "docs/a.md"); });
    tree("link-file-up", (t) => { t.put("a.md", missing); t.link(".claude/CLAUDE.md", "../a.md"); });
    tree("link-dir", (t) => { t.put("shared/skills/s/SKILL.md", missing); t.link(".claude/skills", "../shared/skills", "dir"); });
    tree("link-dir-rules", (t) => { t.put("shared/r/a.md", missing); t.link(".claude/rules", "../shared/r", "dir"); });
    tree("junction-inside", (t) => { t.put("shared/skills/s/SKILL.md", missing); fs.mkdirSync(t.at(".claude")); t.link(".claude/skills", t.at("shared/skills"), "junction"); });
    tree("junction-outside", (t) => { fs.mkdirSync(path.join(base, "outside-j/s"), { recursive: true }); fs.writeFileSync(path.join(base, "outside-j/s/SKILL.md"), "@secret-marker.md\n"); fs.mkdirSync(t.at(".claude")); t.put("CLAUDE.md", "hi\n"); t.link(".claude/skills", path.join(base, "outside-j"), "junction"); });
    tree("link-escape-file", (t) => { fs.writeFileSync(path.join(base, "secret.md"), "@secret-marker.md\n"); t.put("CLAUDE.md", "@out.md\n"); t.link("out.md", "../secret.md"); });
    tree("link-escape-dir", (t) => { fs.mkdirSync(path.join(base, "outside-d/s"), { recursive: true }); fs.writeFileSync(path.join(base, "outside-d/s/SKILL.md"), "@secret-marker.md\n"); t.put("CLAUDE.md", "hi\n"); t.link(".claude/skills", "../../outside-d", "dir"); });
    tree("link-absolute-inside", (t) => { t.put("a.md", missing); t.link("CLAUDE.md", t.at("a.md")); });
    tree("link-absolute-outside", (t) => { fs.writeFileSync(path.join(base, "abs.md"), "@secret-marker.md\n"); t.link("CLAUDE.md", path.join(base, "abs.md")); });
    tree("link-loop", (t) => { t.link("CLAUDE.md", "AGENTS.md"); t.link("AGENTS.md", "CLAUDE.md"); });
    tree("link-self-dir", (t) => { t.put("d/CLAUDE.md", missing); t.link("d/again", "..", "dir"); });
    tree("link-chain", (t) => { t.put("c.md", missing); t.link("b.md", "c.md"); t.link("CLAUDE.md", "b.md"); });
    tree("link-dangling", (t) => { t.put("AGENTS.md", missing); t.put(".claude/settings.json", "{}\n"); t.link("CLAUDE.md", "nowhere.md"); });
    tree("link-dotdot-through", (t) => { t.put("b/c/f.md"); t.put("b/x.md"); t.link("a/l", "../b/c", "dir"); t.put("CLAUDE.md", "@a/l/../x.md\n"); });
    tree("link-import-dir", (t) => { t.put("real/a.md", missing); t.link("docs", "real", "dir"); t.put("CLAUDE.md", "@docs/a.md\n[x](docs/gone.md)\n"); });
    tree("hardlink", (t) => { t.put("a.md", missing); t.attempt("hardlink", () => fs.linkSync(t.at("a.md"), t.at("CLAUDE.md"))); });
    for (const [name, type] of [["root-is-link", "dir"], ["root-is-junction", "junction"]]) {
        tree(`${name}-target`, (t) => { t.put("CLAUDE.md", missing); t.attempt(name, () => fs.symlinkSync(t.root, path.join(base, name), type)); });
        trees.push({ name, root: path.join(base, name), problems: [] });
    }

    tree("letters-import", (t) => { t.put("docs/a.md", missing); t.put("CLAUDE.md", "@Docs/A.md\n[x](DOCS/a.md)\n"); });
    tree("letters-lower-claude", (t) => { t.put("claude.md", missing); });
    tree("letters-mixed-folders", (t) => { t.put(".Claude/Skills/s/skill.md", missing); t.put(".GitHub/Copilot-Instructions.md", "[x](gone.md)\n"); });
    tree("letters-ignore", (t) => { t.put(".gitignore", "Secret.md\nBUILD/\n"); t.put("secret.md"); t.put("build/CLAUDE.md", missing); t.put("CLAUDE.md", "@secret.md\n"); });
    tree("letters-link-target", (t) => { t.put("docs/a.md", missing); t.link("CLAUDE.md", "DOCS/A.md"); });

    const nfc = "caf\u00e9";
    const nfd = "cafe\u0301";
    tree("unicode-same", (t) => { t.put(`docs/${nfc}.md`, missing); t.put("docs/\u65e5\u672c.md"); t.put("docs/\u{1F600}.md"); t.put("CLAUDE.md", `@docs/${nfc}.md\n@docs/\u65e5\u672c.md\n@docs/\u{1F600}.md\n`); });
    tree("unicode-nfd-file", (t) => { t.put(`${nfd}.md`, missing); t.put("CLAUDE.md", `@${nfc}.md\n`); });
    tree("unicode-nfc-file", (t) => { t.put(`${nfc}.md`, missing); t.put("CLAUDE.md", `@${nfd}.md\n`); });
    tree("unicode-folder", (t) => { t.put(".claude/skills/\u00fc\u00f1/SKILL.md", missing); t.put("\u4e2d/CLAUDE.md", missing); });
    tree("unicode-link", (t) => { t.put(`${nfc}/\u65e5.md`, missing); t.link("CLAUDE.md", `${nfc}/\u65e5.md`); });
    tree("spaces-parens", (t) => { t.put("my docs/a (1).md", missing); t.put("CLAUDE.md", "@my\\ docs/a\\ (1).md\n[x](<my docs/a (1).md>)\n[y](my%20docs/gone.md)\n"); });

    tree("path-backslash-import", (t) => { t.put("docs/a.md", missing); t.put("CLAUDE.md", "@docs\\a.md\n[x](docs\\a.md)\n"); });
    tree("path-drive-import", (t) => { t.put("CLAUDE.md", "@C:/nothing.md\n@C:\\nothing.md\n@\\\\server\\share\\a.md\n"); });
    tree("path-reserved-import", (t) => { t.put("a.md"); t.put("CLAUDE.md", "@CON.md\n@a.md.\n@a.md:stream\n@nul\n"); });
    tree("path-long", (t) => { const deep = Array(5).fill("d".repeat(60)).join("/"); t.put(`${deep}/CLAUDE.md`, missing); t.put("CLAUDE.md", `@${deep}/CLAUDE.md\n`); });
    tree("text-crlf-bom", (t) => { t.put("a.md"); t.put("CLAUDE.md", "\ufeff# t\r\n@a.md\r\n@gone.md\r\n"); t.put(".claude/rules/r.md", "---\r\npaths: \"src/**\"\r\n---\r\n"); });
    tree("win-hidden", (t) => { t.put("CLAUDE.md", missing); if (windows) { t.attempt("attrib", () => execFileSync("attrib", ["+H", "+S", t.at("CLAUDE.md")])); } });

    tree("readonly-files", (t) => { t.put("a.md", missing); t.put("CLAUDE.md", "@a.md\n"); t.put(".gitignore", "z\n"); for (const p of ["a.md", "CLAUDE.md", ".gitignore"]) t.readOnly(p); }, { unpatched: true });
    tree("unreadable-file", (t) => { t.put("CLAUDE.md"); t.deny("CLAUDE.md"); });
    tree("unreadable-import", (t) => { t.put("secret.md"); t.put("CLAUDE.md", "@secret.md\n"); t.deny("secret.md"); });
    tree("unreadable-ignore", (t) => { t.put(".gitignore", "a\n"); t.put("CLAUDE.md"); t.deny(".gitignore"); });
    tree("unreadable-dir", (t) => { t.put("locked/a.md"); t.put("CLAUDE.md", "@locked/a.md\n"); t.deny("locked"); });
    tree("unreadable-agents-dir", (t) => { t.put(".claude/agents/a.md"); t.deny(".claude/agents"); });
    tree("unreadable-root", (t) => { t.put("CLAUDE.md"); t.deny("."); });

    for (const name of fs.readdirSync(casesDir).sort()) {
        const source = path.join(casesDir, name);
        const spec = JSON.parse(fs.readFileSync(path.join(source, "case.json"), "utf8"));
        tree(`conf-${name}`, (t) => {
            const repo = path.join(source, "repo");
            if (fs.existsSync(repo)) {
                t.attempt("copy repo", () => fs.cpSync(repo, t.root, { recursive: true, verbatimSymlinks: true }));
            }
            for (const entry of spec.files ?? []) {
                const content = entry.content ?? entry.contents ?? "";
                if (entry.path_base64) {
                    const full = Buffer.concat([Buffer.from(`${t.root}/`), Buffer.from(entry.path_base64, "base64")]);
                    t.attempt("write non-UTF-8 name", () => {
                        fs.mkdirSync(full.subarray(0, full.lastIndexOf(0x2f)), { recursive: true });
                        fs.writeFileSync(full, content);
                    });
                } else {
                    t.put(entry.path, content);
                }
            }
            for (const link of spec.links ?? []) {
                const resolved = path.resolve(path.dirname(t.at(link.path)), link.target);
                const isDir = fs.existsSync(resolved) && fs.statSync(resolved).isDirectory();
                t.link(link.path, link.target, isDir ? "dir" : "file");
            }
        });
    }
    return trees;
}
