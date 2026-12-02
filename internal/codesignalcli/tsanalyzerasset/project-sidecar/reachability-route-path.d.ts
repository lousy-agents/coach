import type * as astns from "typescript/unstable/ast";
import type { AstCompiler } from "./reachability-types.js";
/** A route path is a string or template literal that starts with "/" or is "*": a cache's get("key", fn) is not a registration. */
export declare function isRoutePath(argument: astns.Expression, ast: AstCompiler["ast"]): boolean;
//# sourceMappingURL=reachability-route-path.d.ts.map