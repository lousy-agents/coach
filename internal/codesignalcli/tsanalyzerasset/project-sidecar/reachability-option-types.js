import { acceptsFunction } from "./reachability-parameter-type.js";
import { writtenTypeIsUnreadReference, writtenTypeLists } from "./reachability-written-type.js";
import { ROUTE_OPTION_HANDLERS } from "./reachability-route-options.js";
const MAX_TYPE_DEPTH = 3;
/**
 * Whether a type positively declares a property of that name: an object type that lists it, a union or an intersection that has a
 * member that does, or a type parameter whose constraint does. Any, unknown, `object`, `{}`, a `Record<string, unknown>` and an
 * index signature declare nothing, so a request body typed that way is not taken for route options.
 */
function typeDeclaresProperty(type, name, viaIndex, project, compiler, depth = 0) {
    const nonNull = project.checker.getNonNullableType(type) ?? type;
    if (depth >= MAX_TYPE_DEPTH)
        return false;
    if ((nonNull.flags & (compiler.typeFlags.Union | compiler.typeFlags.Intersection)) !== 0) {
        return nonNull.getTypes().some((member) => typeDeclaresProperty(member, name, viaIndex, project, compiler, depth + 1));
    }
    if ((nonNull.flags & compiler.typeFlags.TypeParameter) !== 0) {
        const constraint = project.checker.getBaseConstraintOfType(nonNull);
        return constraint !== undefined && constraint !== nonNull && typeDeclaresProperty(constraint, name, viaIndex, project, compiler, depth + 1);
    }
    if ((nonNull.flags & compiler.typeFlags.Object) === 0)
        return false;
    if (project.checker.getPropertyOfType(nonNull, name) !== undefined)
        return true;
    return viaIndex && project.checker.getIndexInfosOfType(nonNull).some((info) => acceptsFunction(info.valueType, project, compiler));
}
/**
 * What the written options parameter says about the hooks. `lists` is a hook the written type names itself, which the search
 * follows. `declares` is a hook it reaches through anything else (a generic, a mapped type, an intersection, an index signature
 * of handlers), which the search does not read and counts as a bound. With no declared type, a named hook is followed and a bare
 * spread is not.
 */
export function optionAcceptor(declared, node, project, compiler) {
    if (declared === undefined)
        return { lists: () => true, declares: () => true, declaresAnyHandlerOrHook: false };
    const unreadReference = writtenTypeIsUnreadReference(node, declared, compiler);
    const declaresNamed = (name) => typeDeclaresProperty(declared, name, false, project, compiler);
    return {
        lists: (name) => writtenTypeLists(node, name, project, compiler),
        declares: (name) => unreadReference || typeDeclaresProperty(declared, name, true, project, compiler),
        declaresAnyHandlerOrHook: [...ROUTE_OPTION_HANDLERS].some(declaresNamed),
    };
}
//# sourceMappingURL=reachability-option-types.js.map