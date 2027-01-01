import type * as astns from "typescript/unstable/ast";
import type { OriginContext } from "./reachability-origin.js";
/**
 * Whether recognising a file's Prisma clients by where they come from leaves none of their calls unsearched. Every client the
 * file takes from @prisma/client has to be made by `new PrismaClient()` and held by a const (see isHeldClient). A client type a
 * class is handed, a client a function returns or extends, a default import, and a re-export of the package are not that: a
 * call through them is on a value the search cannot trace. Names the file takes from the package for anything else (the Prisma
 * namespace, an enum, a model type) make no client.
 */
export declare function prismaCallsAreSearchable(sf: astns.SourceFile, context: OriginContext): boolean;
//# sourceMappingURL=reachability-prisma-coverage.d.ts.map