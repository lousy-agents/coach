import { parseJsonc } from "./jsonc.js";
/**
 * Finds the configs to open: every `tsconfig.json` under a root, plus every config those reference, and so on. A
 * reference to a directory is that directory's `tsconfig.json`; a reference to a file is used as written. References
 * are read from each config's own text and are not inherited through `extends`. Each config is opened once, in sorted
 * path order. A reference to a config the request does not hold is named and not followed: one that is inside the
 * repository but outside the roots is only informational (the roots decide what a scan reads), one that does not
 * resolve inside the roots, or that leaves the repository, makes the scan incomplete.
 */
export function discoverProjectConfigs(files, roots) {
    const scopedRoots = roots && roots.length > 0 ? roots.map(normalizeRoot) : undefined;
    const inRoots = (path) => !scopedRoots || scopedRoots.some((root) => isWithinRoot(path, root));
    const contentByPath = new Map(files.map((f) => [f.path, f.content_b64]));
    const opened = new Set();
    const graph = new Map();
    const diagnostics = [];
    let complete = true;
    let pending = [...contentByPath.keys()].filter((path) => basename(path) === "tsconfig.json" && inRoots(path)).sort();
    while (pending.length > 0) {
        const next = new Set();
        for (const config of pending) {
            if (opened.has(config))
                continue;
            opened.add(config);
            const targets = [];
            for (const reference of referencesOf(contentByPath.get(config))) {
                const resolved = resolveReference(config, reference);
                if (resolved === undefined) {
                    complete = false;
                    diagnostics.push({ code: "ts_reference_outside_repository", path: config, message: `reference "${reference}" in ${config} points outside the repository, so it is not followed` });
                }
                else if (contentByPath.has(resolved) && inRoots(resolved)) {
                    targets.push(resolved);
                    next.add(resolved);
                }
                else if (!inRoots(resolved)) {
                    diagnostics.push({ code: "ts_reference_outside_roots", path: config, message: `reference "${reference}" in ${config} resolves to ${resolved}, which is outside the scanned roots, so it is not followed` });
                }
                else {
                    complete = false;
                    diagnostics.push({ code: "ts_reference_unresolved", path: config, message: `reference "${reference}" in ${config} resolves to ${resolved}, which is not in the scan` });
                }
            }
            graph.set(config, targets);
        }
        pending = [...next].filter((path) => !opened.has(path)).sort();
    }
    diagnostics.push(...cycleDiagnostics(graph));
    return { paths: [...opened].sort(), diagnostics, complete };
}
function referencesOf(contentB64) {
    if (contentB64 === undefined)
        return [];
    const references = parseJsonc(Buffer.from(contentB64, "base64").toString("utf8"))?.references;
    if (!Array.isArray(references))
        return [];
    return references.flatMap((entry) => {
        const path = typeof entry === "object" && entry !== null ? entry.path : undefined;
        return typeof path === "string" && path !== "" ? [path] : [];
    });
}
/** The repository-relative config a reference names, or undefined when it leaves the repository. */
function resolveReference(fromConfig, reference) {
    if (reference.startsWith("/") || /^[A-Za-z]:[\\/]/.test(reference))
        return undefined;
    const parts = fromConfig.split("/").slice(0, -1);
    for (const segment of reference.replace(/\\/g, "/").split("/")) {
        if (segment === "" || segment === ".")
            continue;
        if (segment === "..") {
            if (parts.length === 0)
                return undefined;
            parts.pop();
        }
        else {
            parts.push(segment);
        }
    }
    const resolved = parts.join("/");
    return /\.json$/i.test(reference) ? resolved : `${resolved === "" ? "" : `${resolved}/`}tsconfig.json`;
}
/** One diagnostic for each config that references a config on the path that leads to it, in sorted order. */
function cycleDiagnostics(graph) {
    const diagnostics = [];
    const done = new Set();
    const onPath = new Set();
    const visit = (config) => {
        onPath.add(config);
        for (const target of graph.get(config) ?? []) {
            if (onPath.has(target)) {
                diagnostics.push({ code: "ts_reference_cycle", path: config, message: `${config} references ${target}, which references it back; each config is opened once` });
            }
            else if (!done.has(target)) {
                visit(target);
            }
        }
        onPath.delete(config);
        done.add(config);
    };
    for (const config of [...graph.keys()].sort())
        if (!done.has(config))
            visit(config);
    return diagnostics;
}
function basename(p) {
    const idx = p.lastIndexOf("/");
    return idx === -1 ? p : p.slice(idx + 1);
}
export function normalizeRoot(root) {
    return root.replace(/^\.\/+/, "").replace(/\/+$/, "");
}
/** An empty root or "." matches every path (an unscoped request treats the whole repository as its root); not exercised by any current fixture. */
export function isWithinRoot(path, root) {
    if (root === "" || root === ".")
        return true;
    return path === root || path.startsWith(`${root}/`);
}
//# sourceMappingURL=discover.js.map