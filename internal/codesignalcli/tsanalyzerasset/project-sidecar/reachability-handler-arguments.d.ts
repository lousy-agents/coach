import type * as astns from "typescript/unstable/ast";
import type { RegistrationShape } from "./reachability-registration.js";
/** One thing a registration passes that might be a function the request reaches. */
export interface HandlerCandidate {
    node: astns.Node;
    /**
     * The candidate sits where a handler is expected, so a call or something unresolvable there is reported. A value in
     * an options object that is not named like a hook is only searched when it is a function, and skipped otherwise.
     */
    expected: boolean;
}
/**
 * Every argument that is not the path is a function the request may reach, middleware included, so each is a candidate; an
 * array literal of them is unpacked one level, and an options object contributes the values of its properties.
 */
export declare function handlerCandidates(call: astns.CallExpression, shape: RegistrationShape, ast: typeof astns): HandlerCandidate[];
//# sourceMappingURL=reachability-handler-arguments.d.ts.map