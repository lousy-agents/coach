import { arrayLiteralBehind, arrayLikeHoldsCallable, hasCallSignature, withoutWrappers } from "./reachability-callable-value.js";
import { isCallToPackage } from "./reachability-package-call.js";
/**
 * Whether an argument handed to a registration-shaped call is a handler the search left unread: a function written in place, an
 * expression whose type has a call signature, a call to anything that is not positively package code, an object literal whose
 * handler property is one of those, or an array literal or spread holding one. Parentheses, `as`, `satisfies`, `<T>` and `!` are
 * looked through, so the operand is judged. A call whose arguments are none of these hands the framework nothing to run, which is what
 * an HTTP client's get and a cache's get with a key look like.
 *
 * A value typed any, or whose type the compiler could not resolve, is not counted on its own: an unresolved import is not read
 * here, so it is a known limit and not a guess.
 */
export function isHandlerLike(argument, project, snapshot, compiler) {
    const { ast } = compiler;
    const operand = withoutWrappers(argument, compiler);
    if (ast.isArrowFunction(operand) || ast.isFunctionExpression(operand))
        return true;
    if (ast.isArrayLiteralExpression(operand))
        return operand.elements.some((element) => isHandlerLike(element, project, snapshot, compiler));
    if (ast.isSpreadElement(operand))
        return spreadHoldsHandler(operand.expression, project, snapshot, compiler);
    if (ast.isObjectLiteralExpression(operand))
        return holdsHandlerProperty(operand, project, snapshot, compiler);
    if (ast.isCallExpression(operand))
        return !isCallToPackage(operand, project, snapshot, compiler);
    return hasCallSignature(operand, project, compiler);
}
/** A spread holds a handler when it spreads an array literal that does, or a value typed as an array or tuple whose element type
 * has a call signature. */
function spreadHoldsHandler(spread, project, snapshot, compiler) {
    const operand = withoutWrappers(spread, compiler);
    const literal = arrayLiteralBehind(operand, project, compiler);
    if (literal !== undefined)
        return isHandlerLike(literal, project, snapshot, compiler);
    return arrayLikeHoldsCallable(operand, project, compiler);
}
function holdsHandlerProperty(options, project, snapshot, compiler) {
    const { ast } = compiler;
    return options.properties.some((property) => {
        if (ast.isSpreadAssignment(property) || property.name === undefined || !ast.isIdentifier(property.name) || property.name.text !== "handler")
            return false;
        if (ast.isMethodDeclaration(property))
            return true;
        if (ast.isPropertyAssignment(property))
            return isHandlerLike(property.initializer, project, snapshot, compiler);
        return ast.isShorthandPropertyAssignment(property) && hasCallSignature(property.name, project, compiler);
    });
}
//# sourceMappingURL=reachability-handler-like.js.map