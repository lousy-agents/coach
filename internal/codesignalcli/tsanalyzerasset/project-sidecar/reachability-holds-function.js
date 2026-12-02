import { containsDynamicImport } from "./reachability-dynamic.js";
import { acceptsFunction } from "./reachability-parameter-type.js";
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
//# sourceMappingURL=reachability-holds-function.js.map