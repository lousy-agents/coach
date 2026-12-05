import type * as astns from "typescript/unstable/ast";
import type { Project } from "typescript/unstable/sync";
import type { AstCompiler } from "./reachability-types.js";
/**
 * Whether the call is shaped like a route registration the search never enters, so that it counts among the registrations an
 * all-clear must cover and raises no gap of its own: a registration whose receiver the compiler cannot say has the method (an
 * optional chain, a union with undefined, a value typed any), a use call with a route path, an element-access call of a
 * registration method, the first method call on a route chain, and a registration method whose path is a name of a string type.
 * Detection is unchanged: this only withholds a sentence.
 */
export declare function isUnenteredRegistrationCall(call: astns.CallExpression, project: Project, compiler: AstCompiler): boolean;
//# sourceMappingURL=reachability-unentered-registrations.d.ts.map