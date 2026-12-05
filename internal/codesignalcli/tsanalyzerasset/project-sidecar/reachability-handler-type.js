import { HANDLER_DEPTH_BOUND, declaredWithType } from "./reachability-callable-value.js";
import { ROUTE_REGISTRATION_METHODS } from "./reachability-registry.js";
const ROUTER_MEMBERS = ["use", "route", ...ROUTE_REGISTRATION_METHODS];
/**
 * Whether a type is one a framework runs: it has a call signature, or it is the global Function type, or it is an array or tuple
 * with an element of such a type (any element, for a tuple), or a union with such a member, or an object whose handler property
 * has such a type. `any`, `unknown` and an error type are not, and neither are primitives and objects without these. A type
 * nested past the depth bound is read as unread.
 *
 * A router is callable and registers routes (Express's Router, a Fastify instance), and is not a function the search could have
 * entered; where a caller says so, a callable type with a registration member is left out, and an array of such types with it.
 *
 * An array's element type is read through the number index, because an array-like value need not be a type reference, and the
 * checker's getTypeArguments panics on one that is not; it is asked only of an array or a tuple.
 */
export function isHandlerType(type, project, compiler, skipRouters = false, depth = 0) {
    if (depth > HANDLER_DEPTH_BOUND)
        return true;
    if ((type.flags & (compiler.typeFlags.Any | compiler.typeFlags.Unknown)) !== 0)
        return false;
    if (project.checker.getSignaturesOfType(type, compiler.signatureKind.Call).length > 0)
        return !(skipRouters && isRouterType(type, project));
    if ((type.flags & compiler.typeFlags.Union) !== 0)
        return type.getTypes().some((member) => isHandlerType(member, project, compiler, skipRouters, depth + 1));
    return (isGlobalFunctionType(type, compiler) ||
        elementTypesOf(type, project, compiler).some((element) => isHandlerType(element, project, compiler, skipRouters, depth + 1)) ||
        holdsHandlerProperty(type, project, compiler, skipRouters, depth));
}
function isRouterType(type, project) {
    return ROUTER_MEMBERS.some((name) => project.checker.getPropertyOfType(type, name) !== undefined);
}
function isGlobalFunctionType(type, compiler) {
    const symbol = type.getSymbol();
    return symbol !== undefined && symbol.name === "Function" && (symbol.flags & compiler.symbolFlags.Interface) !== 0;
}
function holdsHandlerProperty(type, project, compiler, skipRouters, depth) {
    const property = project.checker.getPropertyOfType(type, "handler");
    const propertyType = property === undefined ? undefined : project.checker.getTypeOfSymbol(property);
    return propertyType !== undefined && isHandlerType(propertyType, project, compiler, skipRouters, depth + 1);
}
function elementTypesOf(type, project, compiler) {
    if (project.checker.isArrayType(type) || project.checker.isTupleType(type))
        return project.checker.getTypeArguments(type);
    if (!project.checker.isArrayLikeType(type))
        return [];
    const numberIndex = project.checker.getIndexInfosOfType(type).find((info) => (info.keyType.flags & compiler.typeFlags.NumberLike) !== 0);
    return numberIndex === undefined ? [] : [numberIndex.valueType];
}
/** Whether the value of an expression has a type a framework runs (see isHandlerType). */
export function hasHandlerType(expression, project, compiler, skipRouters = false) {
    const type = project.checker.getTypeAtLocation(expression);
    return type !== undefined && isHandlerType(type, project, compiler, skipRouters);
}
/** Whether a value typed as an array or tuple holds elements of a type a framework runs. */
export function arrayLikeHoldsCallable(expression, project, compiler, skipRouters = false) {
    const type = project.checker.getTypeAtLocation(expression);
    return type !== undefined && elementTypesOf(type, project, compiler).some((element) => isHandlerType(element, project, compiler, skipRouters, 1));
}
/** Whether an object-typed value has a handler property of a type a framework runs, as a spread of an options object does. */
export function holdsHandlerPropertyByType(expression, project, compiler) {
    const type = project.checker.getTypeAtLocation(expression);
    return type !== undefined && holdsHandlerProperty(type, project, compiler, false, 0);
}
/**
 * Whether a value has a type that only reads as nothing because the standard library is missing: the checker types an array as
 * the empty object type and a Promise or Function as an error type named after what was written, and an object whose handler
 * is one of those is judged by that handler. A value written as any is not one, and neither is an object with members or a call
 * signature.
 */
export function hasLibraryDependentType(expression, project, compiler) {
    const type = project.checker.getTypeAtLocation(expression);
    if (type === undefined)
        return false;
    if (isLibraryDependent(type, project, compiler))
        return true;
    const property = project.checker.getPropertyOfType(type, "handler");
    const propertyType = property === undefined ? undefined : project.checker.getTypeOfSymbol(property);
    return propertyType !== undefined && isLibraryDependent(propertyType, project, compiler);
}
function isLibraryDependent(type, project, compiler) {
    const text = project.checker.typeToString(type);
    if ((type.flags & compiler.typeFlags.Any) !== 0)
        return text !== "any";
    return ((type.flags & compiler.typeFlags.Object) !== 0 &&
        text === "{}" &&
        project.checker.getPropertiesOfType(type).length === 0 &&
        project.checker.getSignaturesOfType(type, compiler.signatureKind.Call).length === 0);
}
/** Whether a value no handler was found in could not be judged for want of the standard library. A name read through the array
 * literal it is bound to was judged by that literal, unless it was declared with a type that says more. */
export function couldNotBeJudged(operand, boundToLiteral, project, compiler) {
    return (!boundToLiteral || declaredWithType(operand, project, compiler)) && hasLibraryDependentType(operand, project, compiler);
}
//# sourceMappingURL=reachability-handler-type.js.map