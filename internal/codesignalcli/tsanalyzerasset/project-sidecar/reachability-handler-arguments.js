const HOOK_PROPERTY_NAMES = new Set([
    "handler",
    "errorHandler",
    "onRequest",
    "onRequestAbort",
    "preParsing",
    "preValidation",
    "preHandler",
    "preSerialization",
    "onSend",
    "onResponse",
    "onError",
    "onTimeout",
]);
/**
 * Every argument that is not the path is a function the request may reach, middleware included, so each is a candidate; an
 * array literal of them is unpacked one level, and an options object contributes the values of its properties.
 */
export function handlerCandidates(call, shape, ast) {
    const candidates = [];
    for (let index = shape.firstHandler; index < call.arguments.length; index++) {
        const arg = call.arguments[index];
        if (ast.isArrayLiteralExpression(arg)) {
            for (const element of arg.elements)
                candidates.push({ node: element, expected: true });
        }
        else if (ast.isObjectLiteralExpression(arg)) {
            candidates.push(...optionCandidates(arg, ast));
        }
        else {
            candidates.push({ node: arg, expected: true });
        }
    }
    return candidates;
}
function optionCandidates(options, ast) {
    const candidates = [];
    for (const member of options.properties) {
        if (ast.isMethodDeclaration(member)) {
            candidates.push({ node: member, expected: true });
        }
        else if (ast.isPropertyAssignment(member)) {
            candidates.push(...optionValues(member.name, member.initializer, ast));
        }
        else if (ast.isShorthandPropertyAssignment(member)) {
            candidates.push({ node: member, expected: isHookName(member.name, ast) });
        }
    }
    return candidates;
}
function isHookName(name, ast) {
    return (ast.isIdentifier(name) || ast.isStringLiteral(name)) && HOOK_PROPERTY_NAMES.has(name.text);
}
function optionValues(name, value, ast) {
    const expected = isHookName(name, ast);
    const values = ast.isArrayLiteralExpression(value) ? [...value.elements] : [value];
    return values.map((node) => ({ node, expected }));
}
//# sourceMappingURL=reachability-handler-arguments.js.map