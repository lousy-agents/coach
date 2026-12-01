import type { Diagnostic } from "./protocol.js";
/** The configs a scan must not open because their `extends` chain loops, and one diagnostic naming each loop (#1096). */
export interface ExtendsCycles {
    blocked: ReadonlySet<string>;
    diagnostics: Diagnostic[];
}
/**
 * Walks every config's `extends` chain through the configs the request holds. A chain that revisits a config is a cycle
 * that the compiler never finishes reading, so each config on it, each config whose chain reaches it, and each config
 * that references one of those, is blocked rather than opened. A base reached by two paths is not a cycle. A base the request does not hold (an npm package, a
 * file the scan was not sent) ends its chain, as the compiler treats it.
 */
export declare function findExtendsCycles(configs: readonly string[], contentByPath: ReadonlyMap<string, string>, references: ReadonlyMap<string, readonly string[]>): ExtendsCycles;
//# sourceMappingURL=extends-cycles.d.ts.map