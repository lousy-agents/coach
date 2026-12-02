import type * as astns from "typescript/unstable/ast";
import type { Project, Type, UnionType } from "typescript/unstable/sync";

import { acceptsFunction } from "./reachability-parameter-type.js";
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

/** Whether a member of an interface or type literal is a property or method signature with this name. */
function isMemberNamed(member: astns.TypeElement, name: string, ast: typeof astns): boolean {
  if (!ast.isPropertySignatureDeclaration(member) && !ast.isMethodSignatureDeclaration(member)) return false;
  return (ast.isIdentifier(member.name) || ast.isStringLiteral(member.name)) && member.name.text === name;
}

/**
 * Whether the written type lists the property itself: an object type literal, or a plain interface, that names it. An alias, a
 * generic, an intersection, a union, a mapped type and an index signature list nothing, so the search does not read a hook
 * through them.
 */
function writtenTypeLists(node: astns.TypeNode | undefined, name: string, project: Project, compiler: AstCompiler): boolean {
  const { ast } = compiler;
  if (node === undefined) return false;
  if (ast.isTypeLiteralNode(node)) return node.members.some((member) => isMemberNamed(member, name, ast));
  if (!ast.isTypeReferenceNode(node) || !ast.isIdentifier(node.typeName) || node.typeArguments !== undefined) return false;
  const declaration = project.checker.getSymbolAtLocation(node.typeName)?.declarations?.[0]?.resolve(project);
  return declaration !== undefined && ast.isInterfaceDeclaration(declaration) && declaration.members.some((member) => isMemberNamed(member, name, ast));
}

/** The type node the callee writes for the parameter at index, or undefined for a rest parameter or a signature with no declaration. */
export function writtenParameterTypeNode(call: astns.CallExpression, index: number, project: Project): astns.TypeNode | undefined {
  const signature = project.checker.getResolvedSignature(call);
  const declaration = signature?.declaration?.resolve(project) as { parameters?: readonly astns.ParameterDeclaration[] } | undefined;
  const written = declaration?.parameters?.[index];
  return written?.dotDotDotToken === undefined ? written?.type : undefined;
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

/**
 * What the written options parameter says about the hooks. `lists` is a hook the written type names itself, which the search
 * follows. `declares` is a hook it reaches through anything else (a generic, a mapped type, an intersection, an index signature
 * of handlers), which the search does not read and counts as a bound. With no declared type, a named hook is followed and a bare
 * spread is not.
 */
export function optionAcceptor(declared: Type | undefined, node: astns.TypeNode | undefined, project: Project, compiler: AstCompiler): OptionAcceptor {
  if (declared === undefined) return { lists: () => true, declares: () => true, declaresAnyHandlerOrHook: false };
  const declaresNamed = (name: string) => typeDeclaresProperty(declared, name, false, project, compiler);
  return {
    lists: (name) => writtenTypeLists(node, name, project, compiler),
    declares: (name) => typeDeclaresProperty(declared, name, true, project, compiler),
    declaresAnyHandlerOrHook: [...ROUTE_OPTION_HANDLERS].some(declaresNamed),
  };
}
