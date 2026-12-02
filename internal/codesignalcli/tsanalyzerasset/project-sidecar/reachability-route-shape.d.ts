import type * as astns from "typescript/unstable/ast";
import type { Project } from "typescript/unstable/sync";
import type { AstCompiler } from "./reachability-types.js";
/**
 * What a call's first argument says about being a route path. "route": its text, its template's head or its string literal
 * type starts with "/" or is the catch-all "*", or it is a regular expression, or an array literal holding such a path.
 * "unread": a path the scan cannot read, such as a string-typed parameter, a template that starts with a substitution, an
 * untyped value or an array-typed value. "other": anything else, such as a cache key "k", a full URL or a config object.
 */
export type RoutePathKind = "route" | "unread" | "other";
export declare function routePathKind(path: astns.Expression, project: Project, compiler: AstCompiler): RoutePathKind;
/**
 * Whether call reads as an Express route registration from its syntax and its argument types alone: a route method or use, a
 * first argument that is a route path or a string the scan cannot read (see routePathKind), and a function passed after it.
 * An HTTP client's get with a config object, a cache or Redis get with a key and a callback, and use with no path are not
 * that shape. This is the one definition of the shape; a check that also asks the types about the receiver builds on it.
 */
export declare function looksLikeRouteRegistration(call: astns.CallExpression, project: Project, compiler: AstCompiler): boolean;
//# sourceMappingURL=reachability-route-shape.d.ts.map