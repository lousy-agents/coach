import type * as astns from "typescript/unstable/ast";
import type { Project, Type, UnionType } from "typescript/unstable/sync";

import { acceptsFunction } from "./reachability-parameter-type.js";
import { writtenTypeIsUnreadReference, writtenTypeLists } from "./reachability-written-type.js";
import { ROUTE_OPTION_HANDLERS, type OptionAcceptor } from "./reachability-route-options.js";
import type { AstCompiler } from "./reachability-types.js";

const MAX_TYPE_DEPTH = 3;

/**
 * Whether a type positively declares a property of that name: an object type that lists it, a union or an intersection that has a
 * member that does, or a type parameter whose constraint does. Any, unknown, `object`, `{}`, a `Record<string, unknown>` and an
 * index signature declare nothing, so a request body typed that way is not taken for route options.
 */
function typeDeclaresProperty(type: Type, name: string, viaIndex: boolean, project: Project, compiler: AstCompiler, depth = 0): boolean {
  const nonNull = project.checker.getNonNullableType(type) ?? type;
  if (depth >= MAX_TYPE_DEPTH) return false;
  if ((nonNull.flags & (compiler.typeFlags.Union | compiler.typeFlags.Intersection)) !== 0) {
    return (nonNull as UnionType).getTypes().some((member) => typeDeclaresProperty(member, name, viaIndex, project, compiler, depth + 1));
  }
  if ((nonNull.flags & compiler.typeFlags.TypeParameter) !== 0) {
    const constraint = project.checker.getBaseConstraintOfType(nonNull);
    return constraint !== undefined && constraint !== nonNull && typeDeclaresProperty(constraint, name, viaIndex, project, compiler, depth + 1);
  }
  if ((nonNull.flags & compiler.typeFlags.Object) === 0) return false;
  if (project.checker.getPropertyOfType(nonNull, name) !== undefined) return true;
  return viaIndex && project.checker.getIndexInfosOfType(nonNull).some((info) => acceptsFunction(info.valueType, project, compiler));
}

/**
 * What the written options parameter says about the hooks. `lists` is a hook the written type names itself, which the search
 * follows. `declares` is a hook it reaches through anything else (a generic, a mapped type, an intersection, an index signature
 * of handlers), which the search does not read and counts as a bound. With no declared type, a named hook is followed and a bare
 * spread is not.
 */
export function optionAcceptor(declared: Type | undefined, node: astns.TypeNode | undefined, project: Project, compiler: AstCompiler): OptionAcceptor {
  if (declared === undefined) return { lists: () => true, declares: () => true, declaresAnyHandlerOrHook: false };
  const unreadReference = writtenTypeIsUnreadReference(node, declared, compiler);
  const declaresNamed = (name: string) => typeDeclaresProperty(declared, name, false, project, compiler);
  return {
    lists: (name) => writtenTypeLists(node, name, project, compiler),
    declares: (name) => unreadReference || typeDeclaresProperty(declared, name, true, project, compiler),
    declaresAnyHandlerOrHook: [...ROUTE_OPTION_HANDLERS].some(declaresNamed),
  };
}
