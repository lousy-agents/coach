import type * as astns from "typescript/unstable/ast";
import { type ReceiverJudge, type RegistrationShape } from "./reachability-registration-shape.js";
export declare function useShape(call: astns.CallExpression, callee: astns.PropertyAccessExpression, ast: typeof astns, sf: astns.SourceFile, judge: ReceiverJudge): RegistrationShape | undefined;
export declare function optionsRouteShape(call: astns.CallExpression, callee: astns.PropertyAccessExpression, ast: typeof astns, sf: astns.SourceFile): RegistrationShape | undefined;
//# sourceMappingURL=reachability-registration-forms.d.ts.map