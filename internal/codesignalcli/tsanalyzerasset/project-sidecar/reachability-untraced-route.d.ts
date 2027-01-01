import type * as astns from "typescript/unstable/ast";
import type { Project } from "typescript/unstable/sync";
import type { ReachabilityAccumulator } from "./reachability-accumulator.js";
import type { AstCompiler } from "./reachability-types.js";
import { type ProjectSnapshot } from "./vfs.js";
/** What a file's imports of route framework packages say: whether it has any, as a value or as a type only (`import type
 * { Router } from "express"` is how a file that is handed its router usually says so), and whether all of their types
 * resolved, which decides the remedy the gap can offer. */
export interface RouteImports {
    imports: boolean;
    typesVisible: boolean;
    /** The route framework packages the file imports, in the order it imports them, each named once. */
    packages: string[];
}
export declare function routeImportsOf(sf: astns.SourceFile, project: Project, compiler: AstCompiler): RouteImports;
/** The gap a route-shaped call (see looksLikeRouteRegistration) that the search will not enter raises: one on a receiver the
 * types do not trace, in a file that sees express's types, or a typed route registration whose path the scan cannot read,
 * in such a file or on a receiver whose type express's declarations give, wherever it was imported from. A typed call with
 * a route path is a route the search enters, and so raises none. */
export declare function unsearchedRouteCallGap(call: astns.CallExpression, project: Project, compiler: AstCompiler, routeImports: RouteImports): string | undefined;
export declare function recordUnsearchedRouteCall(call: astns.CallExpression, code: string, sf: astns.SourceFile, snapshot: ProjectSnapshot, acc: ReachabilityAccumulator, ast: typeof astns, routeImports: RouteImports): void;
//# sourceMappingURL=reachability-untraced-route.d.ts.map