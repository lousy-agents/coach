import { CompilerLoadError } from "./compiler-load-error.js";
import { isPackageTarget } from "./compiler-exports.js";
/**
 * Every target of the package's "imports" field, at any depth of conditions and fallbacks, is a file under the package. An imports
 * target may name another package, which Node then looks for in node_modules, so one that does not start with "./" is refused.
 */
export function requirePackageImports(pkg) {
    if (importTargets(pkg.imports).some((target) => !isPackageTarget(target))) {
        throw new CompilerLoadError("the resolved TypeScript compiler's imports do not name only files inside its package");
    }
}
function importTargets(value) {
    if (typeof value === "string")
        return [value];
    if (Array.isArray(value))
        return value.flatMap(importTargets);
    if (value !== null && typeof value === "object")
        return Object.values(value).flatMap(importTargets);
    return [];
}
//# sourceMappingURL=compiler-imports.js.map