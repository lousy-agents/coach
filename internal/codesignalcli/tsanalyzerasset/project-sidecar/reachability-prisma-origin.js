import { withoutWrappers } from "./reachability-callable-value.js";
import { originOfName } from "./reachability-origin.js";
import { registrySinkNodeId } from "./reachability-registry.js";
export const PRISMA_PACKAGE = "@prisma/client";
export const PRISMA_CLIENT_CLASS = "PrismaClient";
/**
 * The data-layer call a call is when @prisma/client's types are not in the snapshot: a registry method of the client, or of one
 * of its models (`prisma.$queryRaw(...)`, `prisma.user.findMany()`), on a name that a const holds `new PrismaClient()` for. The
 * client is read from where it comes from, so a name the project gives it, or the modules it passes through, change nothing.
 */
export function sinkByOrigin(call, context) {
    const { ast } = context.compiler;
    const callee = withoutWrappers(call.expression, context.compiler);
    if (!ast.isPropertyAccessExpression(callee))
        return undefined;
    const sinkId = registrySinkNodeId(PRISMA_CLIENT_CLASS, callee.name.text);
    const root = sinkId === undefined ? undefined : clientRoot(callee.expression, context);
    if (sinkId === undefined || root === undefined)
        return undefined;
    const verdict = isPrismaClient(root, context);
    if (verdict === "client")
        return { kind: "sink", sinkId };
    return verdict === "hop_cap" ? { kind: "hop_cap" } : undefined;
}
/** The name the client is reached through: the receiver of the method, or of the model the method is on. */
function clientRoot(receiver, context) {
    const { ast } = context.compiler;
    const value = withoutWrappers(receiver, context.compiler);
    const root = ast.isPropertyAccessExpression(value) ? withoutWrappers(value.expression, context.compiler) : value;
    return ast.isIdentifier(root) ? root : undefined;
}
/** Whether a name holds a Prisma client, by the origin of the value it holds. */
export function isPrismaClient(name, context) {
    const origin = originOfName(name, context);
    if (origin.kind === "hop_cap")
        return "hop_cap";
    return origin.kind === "value" ? clientCreation(origin.expression, context) : "not_client";
}
/** Whether an expression makes a client: `new PrismaClient()`, or `held ?? new PrismaClient()` and `held || new PrismaClient()`,
 * which is how a client is kept across hot reloads. */
function clientCreation(expression, context) {
    const { ast } = context.compiler;
    const value = withoutWrappers(expression, context.compiler);
    if (ast.isBinaryExpression(value) && isFallbackOperator(value.operatorToken.kind, ast))
        return clientCreation(value.right, context);
    if (!ast.isNewExpression(value))
        return "not_client";
    return verdictOfClass(classOrigin(value.expression, context));
}
export function isFallbackOperator(operator, ast) {
    return operator === ast.SyntaxKind.QuestionQuestionToken || operator === ast.SyntaxKind.BarBarToken;
}
/** The origin of the class a `new` makes: a name that is the package's PrismaClient, or `namespace.PrismaClient`. */
function classOrigin(callee, context) {
    const { ast } = context.compiler;
    const target = withoutWrappers(callee, context.compiler);
    if (ast.isIdentifier(target))
        return exportOf(originOfName(target, context), (exported) => exported === PRISMA_CLIENT_CLASS);
    if (!ast.isPropertyAccessExpression(target) || !ast.isIdentifier(target.expression) || target.name.text !== PRISMA_CLIENT_CLASS)
        return undefined;
    return exportOf(originOfName(target.expression, context), (exported) => exported === "*" || exported === "=");
}
function exportOf(origin, accepts) {
    if (origin.kind === "hop_cap")
        return origin;
    return origin.kind === "package" && origin.specifier === PRISMA_PACKAGE && accepts(origin.exported) ? origin : undefined;
}
function verdictOfClass(origin) {
    if (origin === undefined)
        return "not_client";
    return origin.kind === "hop_cap" ? "hop_cap" : "client";
}
//# sourceMappingURL=reachability-prisma-origin.js.map