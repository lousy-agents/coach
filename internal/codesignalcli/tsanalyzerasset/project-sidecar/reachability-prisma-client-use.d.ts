import type * as astns from "typescript/unstable/ast";
import type { OriginContext } from "./reachability-origin.js";
/** Whether a reference to the class is the `new` of a client that a const holds. */
export declare function isHeldClass(reference: astns.Identifier, context: OriginContext): boolean;
/** `ns.PrismaClient` is the class, so only a held `new` of it is searchable; any other member of the namespace is not a client. */
export declare function isNamespaceUseSearchable(reference: astns.Identifier, context: OriginContext): boolean;
//# sourceMappingURL=reachability-prisma-client-use.d.ts.map