import type * as astns from "typescript/unstable/ast";
import type { Project } from "typescript/unstable/sync";
import { type RegistrationUnit } from "./reachability-route-options.js";
import type { AstCompiler } from "./reachability-types.js";
/**
 * Every expression a route registration hands the search to enter: each handler-bearing argument after the path, with an array
 * literal read as its elements and a route-options object as the handlers and hooks it writes. A value the search cannot take
 * apart (an array held in a variable, a value typed any, an object with a spread or a variable in it) stays one expression, so
 * it is counted as not searched and never read as clean.
 */
export declare function registrationHandlers(call: astns.CallExpression, project: Project, compiler: AstCompiler): RegistrationUnit[];
//# sourceMappingURL=reachability-registration-handlers.d.ts.map