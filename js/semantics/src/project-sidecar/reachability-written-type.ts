import type * as astns from "typescript/unstable/ast";
import type { Project, Type } from "typescript/unstable/sync";

import type { AstCompiler } from "./reachability-types.js";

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
export function writtenTypeLists(node: astns.TypeNode | undefined, name: string, project: Project, compiler: AstCompiler): boolean {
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
 * Whether the written type is a name the scan cannot read: a type reference (not the any, unknown or object keyword) that
 * resolves to any, as a library mapped type (`Partial<...>`) or an unresolved name does, since the sidecar carries no library
 * types. A `Record` of a keyword is a request body's shape, not an options type.
 */
export function writtenTypeIsUnreadReference(node: astns.TypeNode | undefined, declared: Type | undefined, compiler: AstCompiler): boolean {
  const { ast } = compiler;
  if (node === undefined || declared === undefined || !ast.isTypeReferenceNode(node)) return false;
  if ((declared.flags & compiler.typeFlags.Any) === 0) return false;
  const isRecord = ast.isIdentifier(node.typeName) && node.typeName.text === "Record";
  return !(isRecord && node.typeArguments?.[1] !== undefined && !ast.isTypeReferenceNode(node.typeArguments[1]) && !ast.isFunctionTypeNode(node.typeArguments[1]));
}
