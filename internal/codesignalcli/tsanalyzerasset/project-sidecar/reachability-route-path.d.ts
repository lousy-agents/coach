import type * as astns from "typescript/unstable/ast";
import type { Project } from "typescript/unstable/sync";
import type { AstCompiler } from "./reachability-types.js";
/**
 * What a call's first argument says about being a route path. "route": its text, its template's head or its string literal
 * type starts with "/" or is the catch-all "*", or it is a regular expression, or an array literal holding such a path.
 * "unread": a path the scan cannot read, such as a string-typed parameter, a type parameter, a template that starts with a
 * substitution, an untyped value or an array-typed value. "other": a value no route path can be, such as a cache key "k", a
 * full URL, a number or a config object.
 */
export type RoutePathKind = "route" | "unread" | "other";
export declare function routePathKind(path: astns.Expression, project: Project, compiler: AstCompiler): RoutePathKind;
/** A route path is any string or template literal, whatever its text says: main keys a registration on the literal alone. */
export declare function isRoutePath(argument: astns.Expression, ast: AstCompiler["ast"]): boolean;
//# sourceMappingURL=reachability-route-path.d.ts.map