import type * as astns from "typescript/unstable/ast";
import type { Project } from "typescript/unstable/sync";
/**
 * Whether the expression's type is declared by Express itself, which makes it an application, a router or a route
 * whatever it is called. It is only known when the declarations are in the snapshot's node_modules mirror, the same
 * condition the sink match has; otherwise the type is unresolved and the answer is no.
 */
export declare function isExpressTyped(expression: astns.Expression, project: Project): boolean;
//# sourceMappingURL=reachability-express.d.ts.map