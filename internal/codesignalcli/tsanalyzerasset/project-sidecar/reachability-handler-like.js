import { containsDynamicImport } from "./reachability-dynamic.js";
import { acceptsFunction, declaredParameterType, fillsRestParameter, takesHandlerOption } from "./reachability-parameter-type.js";
import { optionAcceptor, writtenParameterType, writtenParameterTypeNode } from "./reachability-option-types.js";
import { routeOptionHandlers } from "./reachability-route-options.js";
/**
 * Whether an argument can be a route handler: a function (an inline one, a named one, a value that is a function or undefined, or
 * the result of a call such as middleware), or an expression that resolves through a dynamic import. A value the compiler types
 * as any counts where the parameter it fills takes a function, where it is a rest parameter, or where no signature resolved: an
 * any-typed config for an HTTP client is no handler.
 */
function isHandlerLike(argument, position, project, compiler) {
    if (containsDynamicImport(argument, compiler.ast))
        return true;
    const type = project.checker.getTypeAtLocation(argument);
    const resolved = position.declared !== undefined;
    if (!type)
        return !resolved;
    if ((type.flags & (compiler.typeFlags.Any | compiler.typeFlags.Unknown)) !== 0)
        return !resolved || position.atRest || acceptsFunction(position.declared, project, compiler);
    if (acceptsFunction(type, project, compiler))
        return true;
    return project.checker.isArrayLikeType(type) && (!resolved || takesArrayOrFunction(position.declared, project, compiler));
}
/** A rest parameter reaches the call as its array type, so an array argument fits a parameter that is an array or takes a function. */
function takesArrayOrFunction(declared, project, compiler) {
    return declared !== undefined && (project.checker.isArrayLikeType(declared) || acceptsFunction(declared, project, compiler));
}
/**
 * Whether the argument at index, after the path, can hold a route handler: a handler itself, an array of them (Express
 * middleware, spread or not), or route options that carry a handler or a hook (a Fastify `{ handler }`, `{ preHandler }`). The
 * decision rests on the resolved signature, so a config object that merely has a function in it (an HTTP client's
 * `validateStatus`) is no registration. Where no signature resolved, an object with a function in it still counts.
 */
export function isHandlerArgument(call, index, project, compiler) {
    const { ast } = compiler;
    const argument = call.arguments[index];
    const position = { declared: declaredParameterType(call, index, project, compiler), atRest: fillsRestParameter(call, index, project) };
    if (ast.isArrayLiteralExpression(argument))
        return argument.elements.some((element) => isHandlerLike(element, position, project, compiler));
    if (ast.isObjectLiteralExpression(argument)) {
        const written = writtenParameterType(call, index, project, compiler);
        return isHandlerOptions(argument, position.declared, optionAcceptor(written, writtenParameterTypeNode(call, index, project), project, compiler), project, compiler);
    }
    return isHandlerLike(argument, position, project, compiler);
}
function isHandlerOptions(options, declared, accepts, project, compiler) {
    if (routeOptionHandlers(options, compiler, accepts, (property) => holdsFunction(property, project, compiler), false).length > 0)
        return true;
    return declared === undefined ? options.properties.some((property) => isHandlerProperty(property, project, compiler)) : takesHandlerOption(declared, project, compiler);
}
/**
 * Whether a property of a route-options object holds a function, a list of them, or a value the compiler cannot type. A string or
 * an object in `handler` is no handler. Without library types every type reads as array-like, so only an object type can be a list.
 */
export function holdsFunction(property, project, compiler) {
    const { ast } = compiler;
    if (ast.isMethodDeclaration(property))
        return true;
    const value = ast.isShorthandPropertyAssignment(property) ? property.name : ast.isPropertyAssignment(property) ? property.initializer : undefined;
    if (value === undefined || !ast.isExpression(value))
        return false;
    if (containsDynamicImport(value, ast))
        return true;
    if (ast.isArrayLiteralExpression(value))
        return value.elements.some((element) => holdsFunctionValue(element, project, compiler));
    return holdsFunctionValue(value, project, compiler);
}
function holdsFunctionValue(value, project, compiler) {
    const type = project.checker.getTypeAtLocation(value);
    if (!type)
        return false;
    if ((type.flags & (compiler.typeFlags.Any | compiler.typeFlags.Unknown)) !== 0)
        return true;
    if (acceptsFunction(type, project, compiler))
        return true;
    return (type.flags & compiler.typeFlags.Object) !== 0 && project.checker.isArrayLikeType(type);
}
function isHandlerProperty(property, project, compiler) {
    const { ast } = compiler;
    if (ast.isMethodDeclaration(property))
        return true;
    return ast.isPropertyAssignment(property) && isHandlerLike(property.initializer, { declared: undefined, atRest: false }, project, compiler);
}
/** Whether the receiver's type has the method the call names, as an Express app, a router and an HTTP client all do. */
export function receiverHasMethod(callee, project) {
    const receiverType = project.checker.getTypeAtLocation(callee.expression);
    return receiverType !== undefined && project.checker.getPropertyOfType(receiverType, callee.name.text) !== undefined;
}
//# sourceMappingURL=reachability-handler-like.js.map