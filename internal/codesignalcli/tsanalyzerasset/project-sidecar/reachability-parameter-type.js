const MAX_TYPE_DEPTH = 3;
/**
 * The type a call's resolved signature declares for the argument at index, or undefined when the compiler resolved no
 * signature (an unresolved receiver), where the argument's own shape is all there is to read.
 */
export function declaredParameterType(call, index, project) {
    const signature = project.checker.getResolvedSignature(call);
    return signature === undefined ? undefined : project.checker.getParameterType(signature, index);
}
/** Whether a value of this type can be called, directly or as a member of a union or an array of them. */
export function acceptsFunction(type, project, compiler, depth = 0) {
    if (type === undefined)
        return false;
    const nonNull = project.checker.getNonNullableType(type) ?? type;
    if (project.checker.getSignaturesOfType(nonNull, compiler.signatureKind.Call).length > 0)
        return true;
    if (depth >= MAX_TYPE_DEPTH)
        return false;
    if ((nonNull.flags & compiler.typeFlags.Union) !== 0) {
        return nonNull.getTypes().some((member) => acceptsFunction(member, project, compiler, depth + 1));
    }
    if (!project.checker.isArrayLikeType(nonNull))
        return false;
    return project.checker.getIndexInfosOfType(nonNull).some((info) => acceptsFunction(info.valueType, project, compiler, depth + 1));
}
/** Whether a parameter of this type takes route options that carry the handler, as a Fastify `{ handler }` does. */
export function takesHandlerOption(declared, project, compiler) {
    const nonNull = project.checker.getNonNullableType(declared) ?? declared;
    const property = project.checker.getPropertyOfType(nonNull, "handler");
    return property !== undefined && acceptsFunction(project.checker.getTypeOfSymbol(property), project, compiler);
}
//# sourceMappingURL=reachability-parameter-type.js.map