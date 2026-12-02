import type * as astns from "typescript/unstable/ast";
export interface RegistrationShape {
    callee: astns.PropertyAccessExpression;
    /** The route's path literal. */
    route: astns.StringLiteral;
    /** Index, among the call's arguments, of the first function the request may reach. */
    firstHandler: number;
}
/**
 * The two ways a route is registered: `<receiver>.<verb>("/path", ...handlers)`, and the chained
 * `<receiver>.route("/path").<verb>(...handlers)`, where more verbs may follow the first. The chained form has
 * no path argument of its own, so it is recognised by the `.route("/path")` call that starts the chain.
 */
export declare function registrationShape(call: astns.CallExpression, ast: typeof astns): RegistrationShape | undefined;
//# sourceMappingURL=reachability-registration.d.ts.map