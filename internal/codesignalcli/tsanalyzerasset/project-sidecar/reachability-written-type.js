/** Whether a member of an interface or type literal is a property or method signature with this name. */
function isMemberNamed(member, name, ast) {
    if (!ast.isPropertySignatureDeclaration(member) && !ast.isMethodSignatureDeclaration(member))
        return false;
    return (ast.isIdentifier(member.name) || ast.isStringLiteral(member.name)) && member.name.text === name;
}
/**
 * Whether the written type lists the property itself: an object type literal, or a plain interface, that names it. An alias, a
 * generic, an intersection, a union, a mapped type and an index signature list nothing, so the search does not read a hook
 * through them.
 */
export function writtenTypeLists(node, name, project, compiler) {
    const { ast } = compiler;
    if (node === undefined)
        return false;
    if (ast.isTypeLiteralNode(node))
        return node.members.some((member) => isMemberNamed(member, name, ast));
    if (!ast.isTypeReferenceNode(node) || !ast.isIdentifier(node.typeName) || node.typeArguments !== undefined)
        return false;
    const declaration = project.checker.getSymbolAtLocation(node.typeName)?.declarations?.[0]?.resolve(project);
    return declaration !== undefined && ast.isInterfaceDeclaration(declaration) && declaration.members.some((member) => isMemberNamed(member, name, ast));
}
/** The type node the callee writes for the parameter at index, or undefined for a rest parameter or a signature with no declaration. */
export function writtenParameterTypeNode(call, index, project) {
    const signature = project.checker.getResolvedSignature(call);
    const declaration = signature?.declaration?.resolve(project);
    const written = declaration?.parameters?.[index];
    return written?.dotDotDotToken === undefined ? written?.type : undefined;
}
/** The hooks the callee's written options parameter lists itself. */
export function optionAcceptor(node, project, compiler) {
    return { lists: (name) => writtenTypeLists(node, name, project, compiler) };
}
//# sourceMappingURL=reachability-written-type.js.map