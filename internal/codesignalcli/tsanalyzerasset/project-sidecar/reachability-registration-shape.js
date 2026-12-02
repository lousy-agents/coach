export function isLiteralPath(node, ast) {
    return node !== undefined && (ast.isStringLiteral(node) || ast.isNoSubstitutionTemplateLiteral(node));
}
export function pathLabel(node, ast, sf) {
    if (isLiteralPath(node, ast))
        return node.text;
    return sf.text.slice(node.getStart(sf), node.end).replace(/\s+/g, " ").trim();
}
//# sourceMappingURL=reachability-registration-shape.js.map