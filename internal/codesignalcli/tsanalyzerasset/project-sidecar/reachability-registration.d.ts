import type * as astns from "typescript/unstable/ast";
import { type ReceiverJudge, type RegistrationShape } from "./reachability-registration-shape.js";
export type { ReceiverJudge, RegistrationShape };
/**
 * How a route is registered. `<receiver>.<verb>(path, ...handlers)` and `<receiver>.route(path).<verb>(...handlers)`,
 * where more verbs may follow the first, are registrations when the path is a literal, or the receiver is known to be
 * Express, whatever the path expression is. `<express receiver>.use(...)` takes an optional path and then handlers.
 * `<receiver>.route({ ...options })` carries its handler in the options.
 */
export declare function registrationShape(call: astns.CallExpression, ast: typeof astns, sf: astns.SourceFile, judge: ReceiverJudge): RegistrationShape | undefined;
//# sourceMappingURL=reachability-registration.d.ts.map