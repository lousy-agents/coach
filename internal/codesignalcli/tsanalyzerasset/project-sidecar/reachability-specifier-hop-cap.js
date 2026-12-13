import { expressReceiverOf } from "./reachability-express-origin.js";
import { looksLikeRouteRegistration } from "./reachability-route-shape.js";
import { receiverHasMethod } from "./reachability-routes.js";
/**
 * Whether the call has a route registration's shape on a receiver whose binding passes through more first-party re-exports than
 * the search follows (ORIGIN_HOP_CAP), so it could not say whether the receiver is an Express application. Such a call is
 * not entered and not skipped: it is named.
 */
export function isHopCappedRouteCall(call, project, snapshot, compiler) {
    if (!looksLikeRouteRegistration(call, project, compiler))
        return false;
    const callee = call.expression;
    return !receiverHasMethod(callee, project) && expressReceiverOf(callee.expression, { project, snapshot, compiler }) === "hop_cap";
}
//# sourceMappingURL=reachability-specifier-hop-cap.js.map