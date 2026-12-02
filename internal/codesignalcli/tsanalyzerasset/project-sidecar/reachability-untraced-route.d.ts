import type * as astns from "typescript/unstable/ast";
import type { Project } from "typescript/unstable/sync";
import type { ReachabilityAccumulator } from "./reachability-accumulator.js";
import type { AstCompiler } from "./reachability-types.js";
import type { ProjectSnapshot } from "./vfs.js";
/** Whether sf imports a route framework package, as a value or as a type only: `import type { Router } from "express"` is how
 * a file that is handed its router usually says so. */
export declare function importsRoutePackage(sf: astns.SourceFile, ast: typeof astns): boolean;
/**
 * Whether call has the shape of a route registration on a receiver the types do not trace: a route method or use, a string
 * literal path first, and a function passed after it. An HTTP client's get with a config object, and use with no path, are
 * not that shape.
 */
export declare function isUntracedRouteShapedCall(call: astns.CallExpression, project: Project, compiler: AstCompiler): boolean;
export declare function recordUntracedRouteCall(call: astns.CallExpression, sf: astns.SourceFile, snapshot: ProjectSnapshot, acc: ReachabilityAccumulator): void;
//# sourceMappingURL=reachability-untraced-route.d.ts.map