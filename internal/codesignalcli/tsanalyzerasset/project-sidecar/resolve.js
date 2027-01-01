import { resolvePackageExports } from "./resolve-exports.js";
import { emittedToSourceExtension } from "./source-extensions.js";
import { VIRTUAL_ROOT } from "./vfs.js";
/**
 * Manual, hand-rolled specifier resolver used only where the real TS
 * checker cannot help: require() calls (TS never tracks these without an
 * ambient `require` typing from @types/node, which snapshots do not ship)
 * and as a fallback when the checker's own resolution comes back empty.
 * Static import/export declarations are resolved primarily through the
 * real TS checker (see edges.ts).
 *
 * A bare specifier is tried against `aliases` first, then against workspace
 * packages. A specifier that an alias pattern claims but whose targets are
 * missing is "unresolved" rather than "external": the snapshot has no
 * node_modules, so the only way to tell a broken alias from a package is that
 * a package is never claimed by a specific pattern. A catch-all `*` pattern
 * claims every package, so its misses stay "external".
 */
export function resolveSpecifier(fromVirtualPath, specifier, snapshot, aliases) {
    if (isRelativeSpecifier(specifier)) {
        const resolved = resolveRelative(fromVirtualPath, specifier, snapshot.nonMirrorVirtualPaths);
        return resolved ? { kind: "snapshot", virtualPath: resolved } : { kind: "unresolved" };
    }
    const viaAlias = aliases ? matchPathAlias(specifier, aliases, snapshot.nonMirrorVirtualPaths) : undefined;
    if (viaAlias?.virtualPath)
        return { kind: "snapshot", virtualPath: viaAlias.virtualPath };
    const resolved = resolvePackageSpecifier(specifier, snapshot);
    if (resolved)
        return { kind: "snapshot", virtualPath: resolved };
    return viaAlias?.claimedBySpecificPattern ? { kind: "unresolved" } : { kind: "external" };
}
export function isRelativeSpecifier(spec) {
    return spec === "." || spec === ".." || spec.startsWith("./") || spec.startsWith("../");
}
function resolveRelative(fromVirtualPath, specifier, paths) {
    const dir = fromVirtualPath.slice(0, fromVirtualPath.lastIndexOf("/"));
    const joined = normalizeVirtualPath(`${dir}/${specifier}`);
    return probeCandidates(joined, paths);
}
/**
 * Tries, in order: a `.js`/`.jsx`/`.mjs`/`.cjs` specifier rewritten to `.ts`/`.tsx`/`.mts`/`.cts`; the exact path; then
 * `.ts`/`.tsx`/`.d.ts` appended and `/index.ts`/`/index.tsx`, to the exact path only, as the compiler does: `./odd.cjs` can
 * name `odd.cjs.ts` or a directory `odd.cjs`, and never `odd.cts.ts`.
 */
function probeCandidates(base, paths) {
    const rewritten = emittedToSourceExtension(base);
    const candidates = [rewritten, base, ...appendedCandidates(base)];
    for (const candidate of candidates) {
        if (paths.has(candidate))
            return candidate;
    }
    return undefined;
}
/** What a path with no extension to rewrite can name: the path plus a source extension, or a directory's index. */
function appendedCandidates(path) {
    return [`${path}.ts`, `${path}.tsx`, `${path}.d.ts`, `${path}/index.ts`, `${path}/index.tsx`];
}
function matchPathAlias(specifier, aliases, paths) {
    const pattern = bestMatchingPattern(specifier, Object.keys(aliases.paths));
    if (pattern === undefined)
        return undefined;
    const star = pattern.indexOf("*");
    const capture = star < 0 ? "" : specifier.slice(star, specifier.length - (pattern.length - star - 1));
    for (const target of aliases.paths[pattern] ?? []) {
        const substituted = star < 0 ? target : substituteFirstStar(target, capture);
        const hit = probeCandidates(normalizeVirtualPath(`${aliases.baseDirVirtual}/${substituted}`), paths);
        if (hit)
            return { virtualPath: hit, claimedBySpecificPattern: true };
    }
    return { claimedBySpecificPattern: pattern !== "*" };
}
// TypeScript 7 substitutes only the first "*" of a paths target (it reports
// TS5062 for any other "*" but still resolves with the target), and inserts
// the capture literally, never as a replacement pattern.
function substituteFirstStar(target, capture) {
    const targetStar = target.indexOf("*");
    if (targetStar < 0)
        return target;
    return target.slice(0, targetStar) + capture + target.slice(targetStar + 1);
}
/**
 * Mirrors the checker's choice: an exact (wildcard-free) pattern wins
 * outright, otherwise the matching wildcard pattern with the longest prefix.
 */
function bestMatchingPattern(specifier, patterns) {
    let best;
    let bestPrefixLength = -1;
    for (const pattern of patterns) {
        const star = pattern.indexOf("*");
        if (star < 0) {
            if (pattern === specifier)
                return pattern;
            continue;
        }
        const prefix = pattern.slice(0, star);
        const suffix = pattern.slice(star + 1);
        const matches = specifier.length >= prefix.length + suffix.length && specifier.startsWith(prefix) && specifier.endsWith(suffix);
        if (matches && prefix.length > bestPrefixLength) {
            best = pattern;
            bestPrefixLength = prefix.length;
        }
    }
    return best;
}
function resolvePackageSpecifier(specifier, snapshot) {
    for (const info of snapshot.packagesByName.values()) {
        if (specifier !== info.name && !specifier.startsWith(`${info.name}/`))
            continue;
        const subpath = specifier === info.name ? "." : `.${specifier.slice(info.name.length)}`;
        const target = resolvePackageExports(info.exports, info.main, subpath);
        if (target === undefined)
            continue;
        const full = normalizeVirtualPath(`${info.dirVirtual}/${target}`);
        if (snapshot.nonMirrorVirtualPaths.has(full))
            return full;
        const probed = probeCandidates(full, snapshot.nonMirrorVirtualPaths);
        if (probed)
            return probed;
    }
    return undefined;
}
export function normalizeVirtualPath(p) {
    const parts = p.split("/");
    const out = [];
    for (const part of parts) {
        if (part === "" || part === ".")
            continue;
        if (part === "..") {
            out.pop();
            continue;
        }
        out.push(part);
    }
    return out.length === 0 ? VIRTUAL_ROOT : `/${out.join("/")}`;
}
//# sourceMappingURL=resolve.js.map