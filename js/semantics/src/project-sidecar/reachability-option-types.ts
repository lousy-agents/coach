import type * as astns from "typescript/unstable/ast";
import type { Project, Type, UnionType } from "typescript/unstable/sync";

import { ROUTE_OPTION_HANDLERS, type OptionAcceptor } from "./reachability-route-options.js";
import type { AstCompiler } from "./reachability-types.js";

const MAX_TYPE_DEPTH = 3;

/**
 * Whether a type positively declares a property of that name: an object type that lists it, a union or an intersection that has a
 * member that does, or a type parameter whose constraint does. Any, unknown, `object`, `{}`, a `Record<string, unknown>` and an
 * index signature declare nothing, so a request body typed that way is not taken for route options.
 */
function typeDeclaresProperty(type: Type, name: string, project: Project, compiler: AstCompiler, depth = 0): boolean {
  const nonNull = project.checker.getNonNullableType(type) ?? type;
  if (depth >= MAX_TYPE_DEPTH) return false;
  if ((nonNull.flags & (compiler.typeFlags.Union | compiler.typeFlags.Intersection)) !== 0) {
    return (nonNull as UnionType).getTypes().some((member) => typeDeclaresProperty(member, name, project, compiler, depth + 1));
  }
  if ((nonNull.flags & compiler.typeFlags.TypeParameter) !== 0) {
    const constraint = project.checker.getBaseConstraintOfType(nonNull);
    return constraint !== undefined && constraint !== nonNull && typeDeclaresProperty(constraint, name, project, compiler, depth + 1);
  }
  return (nonNull.flags & compiler.typeFlags.Object) !== 0 && project.checker.getPropertyOfType(nonNull, name) !== undefined;
}

/**
 * The type the callee writes for the parameter at index, before the call's own arguments fill in its type parameters: the
 * resolved signature's instantiated type would read a hook off the argument itself, so `D extends object` would "declare" whatever
 * the argument names. A rest parameter and a signature with no declaration fall back to the instantiated type.
 */
export function writtenParameterType(call: astns.CallExpression, index: number, project: Project, compiler: AstCompiler): Type | undefined {
  const signature = project.checker.getResolvedSignature(call);
  if (signature === undefined) return undefined;
  const declaration = signature.declaration?.resolve(project) as { parameters?: readonly astns.ParameterDeclaration[] } | undefined;
  const written = declaration?.parameters?.[index];
  if (written?.type !== undefined && written.dotDotDotToken === undefined) return project.checker.getTypeFromTypeNode(written.type);
  return project.checker.getParameterType(signature, index);
}

/** What the written options parameter positively declares. With no declared type, a named hook counts and a bare spread does not. */
export function optionAcceptor(declared: Type | undefined, project: Project, compiler: AstCompiler): OptionAcceptor {
  if (declared === undefined) return { declares: () => true, declaresAnyHandlerOrHook: false };
  const declares = (name: string) => typeDeclaresProperty(declared, name, project, compiler);
  return { declares, declaresAnyHandlerOrHook: [...ROUTE_OPTION_HANDLERS].some(declares) };
}
