/**
 * TypeScript 7 removed `baseUrl`: its checker resolves `paths` against the declaring config's directory and no bare
 * specifier against anything else. A project that declares it builds on TypeScript 5 or 6, where it still works, so
 * the compiler here reads a copy of each such config rewritten as TypeScript's own migration advises: every `paths`
 * target anchored on `baseUrl`, and `baseUrl` itself tried after the targets. The repository's files are not changed.
 */
import { posix } from "node:path";
import { parseJsonc } from "./jsonc.js";
import { VIRTUAL_ROOT } from "./vfs.js";
export function migrateBaseUrl(projects, files, snapshot) {
    const contents = new Map(files.map((f) => [f.path, f.content_b64]));
    const declared = new Map();
    const rewritten = new Map();
    for (const project of projects) {
        const { baseUrl, paths } = project.compilerOptions;
        const config = snapshot.toRepoPath(project.configFileName);
        if (typeof baseUrl !== "string" || baseUrl === "" || config === undefined)
            continue;
        const directory = posix.normalize(baseUrl).replace(/\/$/, "");
        const inside = directory === VIRTUAL_ROOT || directory.startsWith(`${VIRTUAL_ROOT}/`);
        const text = inside ? rewrite(contents.get(config), posix.dirname(`${VIRTUAL_ROOT}/${config}`), directory, paths) : undefined;
        declared.set(project.configFileName, { config, directory: text === undefined ? undefined : directory });
        if (text !== undefined)
            rewritten.set(config, text);
    }
    if (rewritten.size === 0)
        return { declared };
    return { declared, files: files.map((f) => replaced(f, rewritten)) };
}
function replaced(file, rewritten) {
    const text = rewritten.get(file.path);
    return text === undefined ? file : { ...file, content_b64: Buffer.from(text, "utf8").toString("base64") };
}
function rewrite(content, configDirectory, baseDirectory, paths = {}) {
    const parsed = content === undefined ? undefined : parseJsonc(Buffer.from(content, "base64").toString("utf8"));
    if (parsed === undefined)
        return undefined;
    const anchored = (target) => {
        const relative = posix.relative(configDirectory, posix.resolve(baseDirectory, target));
        return relative.startsWith("../") ? relative : `./${relative}`;
    };
    // TypeScript 5 falls back to baseUrl when every target of the matching pattern misses, so the pattern itself is the
    // last target; "*" does the same for a specifier no pattern matches.
    const migrated = Object.fromEntries(Object.entries({ "*": [], ...paths }).map(([pattern, targets]) => [pattern, [...new Set([...targets, pattern].map(anchored))]]));
    return JSON.stringify({ ...parsed, compilerOptions: { ...parsed.compilerOptions, paths: migrated } });
}
//# sourceMappingURL=base-url.js.map