import { isHandlerArgument } from "./reachability-handler-like.js";
import { declaredParameterType, parameterTakesProperty } from "./reachability-parameter-type.js";
import { routeOptionHandlers } from "./reachability-route-options.js";
/**
 * Every expression a route registration hands the search to enter: each handler-bearing argument after the path, with an array
 * literal read as its elements and a route-options object as its handler and hook properties. A value the search cannot take
 * apart (an array held in a variable, a spread, a value typed any, an object that names no handler) stays one expression, so it is
 * counted as not searched and never read as clean.
 */
export function registrationHandlers(call, project, compiler) {
    const handlers = [];
    call.arguments.forEach((argument, index) => {
        if (index === 0 || !isHandlerArgument(call, index, project, compiler))
            return;
        handlers.push(...unitsOf(call, index, project, compiler));
    });
    return handlers;
}
function unitsOf(call, index, project, compiler) {
    const { ast } = compiler;
    const argument = call.arguments[index];
    if (ast.isArrayLiteralExpression(argument))
        return [...argument.elements];
    if (!ast.isObjectLiteralExpression(argument))
        return [argument];
    const declared = declaredParameterType(call, index, project, compiler);
    const holders = routeOptionHandlers(argument, compiler, (name) => parameterTakesProperty(declared, name, project, compiler));
    return holders.length > 0 ? holders : [argument];
}
//# sourceMappingURL=reachability-registration-handlers.js.map