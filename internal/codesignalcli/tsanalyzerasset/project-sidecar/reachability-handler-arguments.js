import { classifyCalleeGap, enclosingImportDeclaration, leftmostIdentifier } from "./reachability-gaps.js";
import { VIRTUAL_ROOT } from "./vfs.js";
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
            candidates.push(...optionValues(member.name, member.name, ast));
        }
    }
    return candidates;
}
function optionValues(name, value, ast) {
    const expected = (ast.isIdentifier(name) || ast.isStringLiteral(name)) && HOOK_PROPERTY_NAMES.has(name.text);
    const values = ast.isArrayLiteralExpression(value) ? [...value.elements] : [value];
    return values.map((node) => ({ node, expected }));
}
/**
 * A call whose callee is imported from a package (`express.json()`, `cors()`), or bound by `require` of one, is
 * middleware this search has no business entering. A call to a function declared in the project is not. A package
 * is an import that does not resolve into the project, or that resolves into the node_modules mirror of a package
 * the snapshot carries.
 */
export function isCallToPackage(call, project, snapshot, compiler) {
    if (classifyCalleeGap(call, project, snapshot, compiler) === "unresolved_external")
        return true;
    const { ast } = compiler;
    const binding = leftmostIdentifier(call.expression, ast);
    const declaration = binding && project.checker.getSymbolAtLocation(binding)?.declarations?.[0]?.resolve(project);
    if (declaration === undefined)
        return false;
    return isMirroredPackageImport(declaration, project, ast) || isRequiredBinding(declaration, ast);
}
function isMirroredPackageImport(declaration, project, ast) {
    const importDeclaration = enclosingImportDeclaration(declaration, ast);
    if (!importDeclaration || !ast.isStringLiteral(importDeclaration.moduleSpecifier))
        return false;
    const target = project.checker.getSymbolAtLocation(importDeclaration.moduleSpecifier)?.declarations?.[0]?.path;
    return target !== undefined && target.startsWith(`${VIRTUAL_ROOT}/node_modules/`);
}
function isRequiredBinding(declaration, ast) {
    const initializer = ast.isVariableDeclaration(declaration) ? declaration.initializer : undefined;
    return initializer !== undefined && isBareRequire(initializer, ast);
}
function isBareRequire(expression, ast) {
    if (!ast.isCallExpression(expression) || !ast.isIdentifier(expression.expression) || expression.expression.text !== "require")
        return false;
    const specifier = expression.arguments[0];
    return specifier !== undefined && ast.isStringLiteral(specifier) && !specifier.text.startsWith(".") && !specifier.text.startsWith("/");
}
//# sourceMappingURL=reachability-handler-arguments.js.map