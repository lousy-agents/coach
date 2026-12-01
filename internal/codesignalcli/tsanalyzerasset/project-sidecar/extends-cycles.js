import { parseJsonc } from "./jsonc.js";
import { joinSegments } from "./reference-resolve.js";
/**
 * Walks every config's `extends` chain through the configs the request holds. A chain that revisits a config is a cycle
 * that the compiler never finishes reading, so each config on it, each config whose chain reaches it, and each config
 * that references one of those, is blocked rather than opened. A base reached by two paths is not a cycle. A base the request does not hold (an npm package, a
 * file the scan was not sent) ends its chain, as the compiler treats it.
 */
export function findExtendsCycles(configs, contentByPath, references) {
    const bases = new Map();
    const baseOf = (config) => {
        let found = bases.get(config);
        if (found === undefined) {
            found = extendsTargets(config, contentByPath);
            bases.set(config, found);
        }
        return found;
    };
    const blocked = new Set();
    const done = new Set();
    const diagnostics = [];
    const stack = [];
    const visit = (config) => {
        stack.push(config);
        for (const target of baseOf(config)) {
            const at = stack.indexOf(target);
            if (at !== -1) {
                const loop = [...stack.slice(at), target];
                for (const member of stack.slice(at))
                    blocked.add(member);
                diagnostics.push(cycleDiagnostic(loop));
            }
            else if (!done.has(target)) {
                visit(target);
            }
            if (blocked.has(target))
                blocked.add(config);
        }
        stack.pop();
        done.add(config);
    };
    for (const config of [...configs].sort())
        if (!done.has(config))
            visit(config);
    blockReferrers(blocked, references);
    return { blocked, diagnostics };
}
/** The compiler loads the projects a config references when it opens the config, so a config that references a blocked one would stall it too. */
function blockReferrers(blocked, references) {
    let changed = true;
    while (changed) {
        changed = false;
        for (const [config, targets] of references) {
            if (!blocked.has(config) && targets.some((target) => blocked.has(target))) {
                blocked.add(config);
                changed = true;
            }
        }
    }
}
function cycleDiagnostic(loop) {
    return {
        code: "ts_extends_cycle",
        path: loop[0],
        message: `tsconfig extends cycle: ${loop.join(" -> ")}; the configs on the cycle, and those that extend or reference one of them, are not opened`,
    };
}
function extendsTargets(config, contentByPath) {
    const content = contentByPath.get(config);
    if (content === undefined)
        return [];
    const declared = parseJsonc(Buffer.from(content, "base64").toString("utf8"))?.extends;
    const specifiers = typeof declared === "string" ? [declared] : Array.isArray(declared) ? declared : [];
    return specifiers.flatMap((specifier) => {
        const target = typeof specifier === "string" ? resolveExtends(config, specifier) : undefined;
        return target !== undefined && contentByPath.has(target) ? [target] : [];
    });
}
/** A relative `extends` names a file beside the config, with `.json` added when it is left off; a package name or an absolute path names none we hold. */
function resolveExtends(fromConfig, specifier) {
    const written = specifier.replace(/\\/g, "/");
    if (!written.startsWith("./") && !written.startsWith("../"))
        return undefined;
    const joined = joinSegments(fromConfig.split("/").slice(0, -1), written.split("/"));
    if (joined === undefined)
        return undefined;
    return /\.json$/i.test(joined) ? joined : `${joined}.json`;
}
//# sourceMappingURL=extends-cycles.js.map