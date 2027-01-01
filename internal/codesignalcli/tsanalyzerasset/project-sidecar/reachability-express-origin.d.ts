import type * as astns from "typescript/unstable/ast";
import { type OriginContext } from "./reachability-origin.js";
/** Whether a receiver is an Express application or router, read from where its binding comes from, or the search could not
 * tell because a chain of re-exports is longer than it follows. */
export type ExpressReceiver = "express" | "not_express" | "hop_cap";
/**
 * Whether the receiver of a route registration is an Express application or router, without express's types: a name that
 * a const holds the result of `express()` or `express.Router()` for, directly or through imports, re-exports and aliases, or
 * that call itself. What a name is called plays no part, only what it imports.
 */
export declare function expressReceiverOf(receiver: astns.Expression, context: OriginContext): ExpressReceiver;
//# sourceMappingURL=reachability-express-origin.d.ts.map