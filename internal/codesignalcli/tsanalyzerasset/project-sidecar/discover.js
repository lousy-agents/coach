import { cycleDiagnostics } from "./reference-cycles.js";
import { judgeReference, referencesOf } from "./reference-resolve.js";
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
    const contentByPath = new Map(files.map((f) => [f.path, f.content_b64]));
    const scope = {
        holds: (path) => contentByPath.has(path),
        inRoots: (path) => !scopedRoots || scopedRoots.some((root) => isWithinRoot(path, root)),
    };
    const state = { opened: new Set(), graph: new Map(), diagnostics: [], complete: true };
    let pending = [...contentByPath.keys()].filter((path) => basename(path) === "tsconfig.json" && scope.inRoots(path)).sort();
    while (pending.length > 0) {
        const next = new Set();
        for (const config of pending) {
            for (const target of openConfig(config, contentByPath.get(config), scope, state))
                next.add(target);
        }
        pending = [...next].filter((path) => !state.opened.has(path)).sort();
    }
    state.diagnostics.push(...cycleDiagnostics(state.graph));
    return { paths: [...state.opened].sort(), diagnostics: state.diagnostics, complete: state.complete };
}
/** Opens one config and returns the configs it references that the scan follows. */
function openConfig(config, contentB64, scope, state) {
    if (state.opened.has(config))
        return [];
    state.opened.add(config);
    const followed = [];
    for (const reference of referencesOf(contentB64)) {
        const outcome = judgeReference(config, reference, scope);
        if (outcome.diagnostic)
            state.diagnostics.push(outcome.diagnostic);
        if (outcome.incomplete)
            state.complete = false;
        if (outcome.target !== undefined)
            followed.push(outcome.target);
    }
    state.graph.set(config, followed);
    return followed;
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