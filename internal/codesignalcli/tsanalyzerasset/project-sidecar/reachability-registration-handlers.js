import { isHandlerArgument } from "./reachability-handler-like.js";
import { routeOptionUnits } from "./reachability-route-options.js";
/**
 * Every expression a route registration hands the search to enter: each handler-bearing argument after the path, with an array
 * literal read as its elements and a route-options object as the handlers and hooks it writes. A value the search cannot take
 * apart (an array held in a variable, a value typed any, an object with a spread or a variable in it) stays one expression, so
 * it is counted as not searched and never read as clean.
 */
export function registrationHandlers(call, project, compiler) {
    const handlers = [];
    call.arguments.forEach((argument, index) => {
        if (index === 0)
            return;
        if (compiler.ast.isObjectLiteralExpression(argument))
            handlers.push(...routeOptionUnits(argument, compiler));
        else if (isHandlerArgument(call, index, project, compiler))
            handlers.push(...unitsOf(argument, compiler));
    });
    return handlers;
}
function unitsOf(argument, compiler) {
    const nodes = compiler.ast.isArrayLiteralExpression(argument) ? [...argument.elements] : [argument];
    return nodes.map((node) => ({ node }));
}
//# sourceMappingURL=reachability-registration-handlers.js.map