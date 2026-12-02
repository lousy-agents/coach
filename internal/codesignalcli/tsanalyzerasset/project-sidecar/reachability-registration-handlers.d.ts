import type * as astns from "typescript/unstable/ast";
import type { Project } from "typescript/unstable/sync";
import { type RegistrationUnit } from "./reachability-route-options.js";
import type { AstCompiler } from "./reachability-types.js";
/**
 * Every expression a route registration hands the search to enter: each handler-bearing argument after the path, with an array
 * literal read as its elements and a route-options object as its handler and hook properties. A value the search cannot take
 * apart (an array held in a variable, a value typed any, an object that names no handler) stays one expression, so it is counted
 * as not searched and never read as clean; a hook or spread in route options it did not read is a bound, and says so.
 */
export declare function registrationHandlers(call: astns.CallExpression, project: Project, compiler: AstCompiler): RegistrationUnit[];
//# sourceMappingURL=reachability-registration-handlers.d.ts.map