import type * as astns from "typescript/unstable/ast";
import type { Project, Symbol as TsSymbol } from "typescript/unstable/sync";
import type { AstCompiler } from "./reachability-types.js";
/** A handler the search can enter as a function: the function itself, and the name it is identified by where it has one. */
export interface ResolvedHandler {
    fn: astns.FunctionDeclaration | astns.ArrowFunction | astns.FunctionExpression;
    name?: string;
}
/**
 * The handler a variable holds: a const, or a let that nothing writes after its declaration, whose initializer is an arrow or
 * a function expression. A var, a let written anywhere in its file, or any other initializer is not one, so a handler that
 * could hold a different function at the call is never searched as if it were this one.
 */
export declare function boundHandler(declaration: astns.Node, symbol: TsSymbol, project: Project, compiler: AstCompiler): ResolvedHandler | undefined;
//# sourceMappingURL=reachability-handler-binding.d.ts.map