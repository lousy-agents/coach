import { GAP_UNMATCHED_SINK_CALL, REACHABILITY_SINK_CLASSES } from "./reachability-registry.js";
import { VIRTUAL_ROOT } from "./vfs.js";
/**
 * The registry sink class a resolved call looks like a sink of, when the registry did not match its declaration: the call
 * names one of the class's sink methods, and either the value it starts from has that class's type, or the method is declared
 * beside the class (a generated Prisma client's delegate, reached through a getter or destructured from the client), or in
 * the class's package (an $extends client's model, declared in the package's runtime library). The registry's class-method
 * match sees none of these, so without this the call would be dropped with nothing said.
 */
export function unmatchedSinkClass(call, declNode, project, compiler) {
    const { ast } = compiler;
    if (!ast.isPropertyAccessExpression(call.expression) || !ast.isIdentifier(call.expression.name))
        return undefined;
    const method = call.expression.name.text;
    const root = rootIdentifier(call.expression, ast);
    const rootTypeName = root ? project.checker.getTypeAtLocation(root)?.getSymbol()?.name : undefined;
    const declaringFile = declNode.getSourceFile();
    return REACHABILITY_SINK_CLASSES.find((sink) => sink.methods.has(method) &&
        (sink.className === rootTypeName ||
            declaresClass(declaringFile, sink.className, ast) ||
            declaringFile.path.startsWith(`${VIRTUAL_ROOT}/node_modules/${sink.moduleSpecifier}/`)))?.className;
}
function declaresClass(sf, className, ast) {
    return sf.statements.some((statement) => ast.isClassDeclaration(statement) && statement.name?.text === className);
}
function rootIdentifier(expr, ast) {
    let cur = expr;
    while (ast.isPropertyAccessExpression(cur))
        cur = cur.expression;
    return ast.isIdentifier(cur) ? cur : undefined;
}
export function recordUnmatchedSinkCall(call, className, sf, snapshot, acc) {
    const file = snapshot.toRepoPath(sf.path) ?? sf.fileName;
    const line = sf.getLineAndCharacterOfPosition(call.getStart(sf)).line + 1;
    acc.recordGap(GAP_UNMATCHED_SINK_CALL, `${file}: ${call.expression.getText(sf)} at line ${line} calls a ${className} method whose declaration the data-layer registry does not recognise, so it was not searched as a data-layer call. ` +
        "To clear this, run without --fail-on-incomplete-coverage, or remove required_layer, which turns the bypass search off.", call, sf, snapshot);
}
//# sourceMappingURL=reachability-unmatched-sink.js.map