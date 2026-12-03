import type { Project, Symbol, Type, UnionOrIntersectionType, UnionType } from "typescript/unstable/sync";
import type * as astns from "typescript/unstable/ast";

import type { AstCompiler } from "./reachability-types.js";

const MAX_TYPE_DEPTH = 3;

/**
 * The type a call's resolved signature declares for the argument at index, or undefined when the compiler resolved no
 * signature (an unresolved receiver), where the argument's own shape is all there is to read. A rest parameter is read from its
 * written type, `Array<H>` or `H[]`, because the compiler hands back any for every argument that fills one.
 */
export function declaredParameterType(call: astns.CallExpression, index: number, project: Project, compiler: AstCompiler): Type | undefined {
  const signature = project.checker.getResolvedSignature(call);
  if (signature === undefined) return undefined;
  const parameters = signature.getParameters();
  const fillsRest = signature.hasRestParameter && index >= parameters.length - 1;
  const written = fillsRest ? restElementType(parameters[parameters.length - 1], project, compiler) : undefined;
  return written ?? project.checker.getParameterType(signature, index);
}

/**
 * Whether a value of this type can hold a function the search never sees. Only a closed object whose every member, down to
 * MAX_TYPE_DEPTH, is plain data is read as clean: a callable, an any or unknown member, an index signature, or a type nested
 * deeper than the search reads is not. A type that contains itself is read once, so a recursive record of data is clean.
 */
export function mayHoldFunction(type: Type | undefined, project: Project, compiler: AstCompiler, path: ReadonlySet<number> = new Set()): boolean {
  if (type === undefined || path.has(type.id)) return false;
  if ((type.flags & (compiler.typeFlags.Any | compiler.typeFlags.Unknown)) !== 0 || acceptsFunction(type, project, compiler)) return true;
  const along = new Set(path).add(type.id);
  if ((type.flags & (compiler.typeFlags.Union | compiler.typeFlags.Intersection)) !== 0) {
    return (type as UnionOrIntersectionType).getTypes().some((member) => mayHoldFunction(member, project, compiler, along));
  }
  if ((type.flags & compiler.typeFlags.Object) === 0) return false;
  if (along.size > MAX_TYPE_DEPTH || project.checker.getIndexInfosOfType(type).length > 0) return true;
  return project.checker.getPropertiesOfType(type).some((property) => mayHoldFunction(project.checker.getTypeOfSymbol(property), project, compiler, along));
}

function restElementType(rest: Symbol | undefined, project: Project, compiler: AstCompiler): Type | undefined {
  const declaration = rest?.declarations?.[0]?.resolve(project);
  if (declaration === undefined || declaration.kind !== compiler.ast.SyntaxKind.Parameter) return undefined;
  const typeNode = (declaration as astns.ParameterDeclaration).type;
  const element = typeNode === undefined ? undefined : elementTypeNode(typeNode, compiler.ast);
  return element === undefined ? undefined : project.checker.getTypeFromTypeNode(element);
}

function elementTypeNode(node: astns.TypeNode, ast: typeof astns): astns.TypeNode | undefined {
  if (ast.isTypeOperatorNode(node)) return elementTypeNode(node.type, ast);
  if (ast.isArrayTypeNode(node)) return node.elementType;
  const isArrayName = ast.isTypeReferenceNode(node) && ast.isIdentifier(node.typeName) && (node.typeName.text === "Array" || node.typeName.text === "ReadonlyArray");
  return isArrayName && ast.isTypeReferenceNode(node) && node.typeArguments?.length === 1 ? node.typeArguments[0] : undefined;
}

/**
 * Whether a value of this type can be called, directly or as a member of a union. An array of them is not read, because the
 * compiler API resolves no element type for an array reference; arrays are decided by the parameter that takes them.
 */
export function acceptsFunction(type: Type | undefined, project: Project, compiler: AstCompiler, depth = 0): boolean {
  if (type === undefined) return false;
  const nonNull = project.checker.getNonNullableType(type) ?? type;
  if (project.checker.getSignaturesOfType(nonNull, compiler.signatureKind.Call).length > 0) return true;
  if (depth >= MAX_TYPE_DEPTH) return false;
  if ((nonNull.flags & compiler.typeFlags.Union) !== 0) {
    return (nonNull as UnionType).getTypes().some((member) => acceptsFunction(member, project, compiler, depth + 1));
  }
  return false;
}
