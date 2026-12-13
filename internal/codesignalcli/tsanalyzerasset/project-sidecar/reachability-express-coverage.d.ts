import type * as astns from "typescript/unstable/ast";
import type { OriginContext } from "./reachability-origin.js";
/**
 * Whether recognising a file's Express applications by where they come from leaves none of its routes unsearched. It does not
 * when a call with a route registration's shape is on a receiver that is not traced to express, or when an application the file
 * creates is handed to code that may register routes on it: a first-party function, or anything the scan cannot read. Using the
 * application as a receiver, mounting it or a router on it, exporting it and handing it to a package (`http.createServer(app)`)
 * are not that.
 */
export declare function expressRoutesAreSearchable(sf: astns.SourceFile, context: OriginContext): boolean;
//# sourceMappingURL=reachability-express-coverage.d.ts.map