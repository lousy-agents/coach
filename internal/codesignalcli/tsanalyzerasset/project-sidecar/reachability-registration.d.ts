import type * as astns from "typescript/unstable/ast";
export interface RegistrationShape {
    callee: astns.PropertyAccessExpression;
    /** The path as written, or "" when the registration has none: it names an inline handler's id. */
    route: string;
    /** Index, among the call's arguments, of the first function the request may reach. */
    firstHandler: number;
}
/** What the checker says about an expression, which the shape of a registration depends on. */
export interface ReceiverJudge {
    /** The expression is typed by Express's own declarations. */
    isExpress(expression: astns.Expression): boolean;
    /** The expression has a string type, so it can only be a path. */
    isStringTyped(expression: astns.Expression): boolean;
}
/**
 * How a route is registered. `<receiver>.<verb>(path, ...handlers)` and `<receiver>.route(path).<verb>(...handlers)`,
 * where more verbs may follow the first, are registrations when the path is a literal, or the receiver is known to be
 * Express, whatever the path expression is. `<express receiver>.use(...)` takes an optional path and then handlers.
 * `<receiver>.route({ ...options })` carries its handler in the options.
 */
export declare function registrationShape(call: astns.CallExpression, ast: typeof astns, sf: astns.SourceFile, judge: ReceiverJudge): RegistrationShape | undefined;
//# sourceMappingURL=reachability-registration.d.ts.map