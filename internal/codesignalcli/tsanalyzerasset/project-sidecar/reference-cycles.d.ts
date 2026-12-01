import type { Diagnostic } from "./protocol.js";
/** One diagnostic for each config that references a config on the path that leads to it, in sorted order. */
export declare function cycleDiagnostics(graph: ReadonlyMap<string, string[]>): Diagnostic[];
//# sourceMappingURL=reference-cycles.d.ts.map