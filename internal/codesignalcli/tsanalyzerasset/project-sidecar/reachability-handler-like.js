import { HANDLER_DEPTH_BOUND, arrayLiteralBehind, declaredWithType, withoutWrappers } from "./reachability-callable-value.js";
import { hasHandlerType, hasLibraryDependentType, holdsHandlerPropertyByType } from "./reachability-handler-type.js";
import { isCallToPackage } from "./reachability-package-call.js";
/**
 * Whether an argument handed to a registration-shaped call is a handler the search left unread: a function written in place, a
 * call to anything that is not positively package code, an object literal whose handler property is one of those, an array
 * literal or spread holding one, a conditional with one in a branch, a name bound to such an array, or any other value the leaf
 * accepts, by default one whose type a framework runs (see isHandlerType). A name bound to an array literal is read through the
 * literal and then by its declared type, so `let chain: Handler[] = []` is a handler. Parentheses, `as`, `satisfies`, `<T>` and `!` are
 * looked through, so the operand is judged. A call whose arguments are none of these hands the framework nothing to run, which is
 * what an HTTP client's get and a cache's get with a key look like.
 *
 * A value typed any, or whose type the compiler could not resolve, is not counted on its own: an unresolved import is not read
 * here, so it is a known limit and not a guess. A name met again on the path being read contributes nothing, so a cycle ends,
 * and a value read past the depth bound, or one that throws, is read as unread.
 */
export function isHandlerLike(argument, project, snapshot, compiler, leaf = (expression) => hasHandlerType(expression, project, compiler)) {
    return readHandlers([argument], project, snapshot, compiler, leaf).unread;
}
export function readHandlers(handlers, project, snapshot, compiler, leaf = (expression) => hasHandlerType(expression, project, compiler)) {
    let undecided = false;
    for (const handler of handlers) {
        const reader = new HandlerReader(project, snapshot, compiler, leaf);
        try {
            if (reader.judge(handler, 0))
                return { unread: true, undecided: false };
        }
        catch {
            return { unread: true, undecided: false };
        }
        undecided = undecided || reader.undecided;
    }
    return { unread: false, undecided };
}
class HandlerReader {
    project;
    snapshot;
    compiler;
    leaf;
    undecided = false;
    visiting = new Set();
    constructor(project, snapshot, compiler, leaf) {
        this.project = project;
        this.snapshot = snapshot;
        this.compiler = compiler;
        this.leaf = leaf;
    }
    judge(argument, depth) {
        const { ast } = this.compiler;
        if (depth > HANDLER_DEPTH_BOUND)
            return true;
        const operand = withoutWrappers(argument, this.compiler);
        if (ast.isArrowFunction(operand) || ast.isFunctionExpression(operand))
            return true;
        if (ast.isSpreadElement(operand))
            return this.judgeNamed(operand.expression, depth);
        if (ast.isConditionalExpression(operand))
            return this.judge(operand.whenTrue, depth + 1) || this.judge(operand.whenFalse, depth + 1);
        if (ast.isObjectLiteralExpression(operand))
            return this.holdsHandlerProperty(operand, depth);
        if (ast.isCallExpression(operand))
            return !isCallToPackage(operand, this.project, this.snapshot, this.compiler);
        return this.judgeNamed(operand, depth);
    }
    judgeNamed(expression, depth) {
        const operand = withoutWrappers(expression, this.compiler);
        const literal = arrayLiteralBehind(operand, this.project, this.compiler);
        const handler = (literal !== undefined && this.judgeArray(literal, depth)) || this.leaf(operand);
        const decidedByLiteral = literal !== undefined && !declaredWithType(operand, this.project, this.compiler);
        if (!handler && !decidedByLiteral && !this.undecided)
            this.undecided = hasLibraryDependentType(operand, this.project, this.compiler);
        return handler;
    }
    judgeArray(literal, depth) {
        if (this.visiting.has(literal))
            return false;
        this.visiting.add(literal);
        try {
            return literal.elements.some((element) => this.judge(element, depth + 1));
        }
        finally {
            this.visiting.delete(literal);
        }
    }
    holdsHandlerProperty(options, depth) {
        const { ast } = this.compiler;
        return options.properties.some((property) => {
            if (ast.isSpreadAssignment(property))
                return holdsHandlerPropertyByType(property.expression, this.project, this.compiler);
            if (property.name === undefined || !ast.isIdentifier(property.name) || property.name.text !== "handler")
                return false;
            if (ast.isMethodDeclaration(property))
                return true;
            if (ast.isPropertyAssignment(property))
                return this.judge(property.initializer, depth + 1);
            return ast.isShorthandPropertyAssignment(property) && this.judge(property.name, depth + 1);
        });
    }
}
//# sourceMappingURL=reachability-handler-like.js.map