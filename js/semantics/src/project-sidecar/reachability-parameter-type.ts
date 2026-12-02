import type { Project, Symbol, Type, UnionType } from "typescript/unstable/sync";
import type * as astns from "typescript/unstable/ast";

import { ROUTE_OPTION_HANDLERS, type OptionAcceptor } from "./reachability-route-options.js";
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

/** Whether the argument at index fills the signature's rest parameter, where a spread or an argument typed any cannot be read. */
export function fillsRestParameter(call: astns.CallExpression, index: number, project: Project): boolean {
  const signature = project.checker.getResolvedSignature(call);
  return signature !== undefined && signature.hasRestParameter && index >= signature.getParameters().length - 1;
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

/** Whether a parameter of this type takes route options that carry the handler, as a Fastify `{ handler }` does. */
export function takesHandlerOption(declared: Type, project: Project, compiler: AstCompiler): boolean {
  const nonNull = project.checker.getNonNullableType(declared) ?? declared;
  const property = project.checker.getPropertyOfType(nonNull, "handler");
  return property !== undefined && acceptsFunction(project.checker.getTypeOfSymbol(property), project, compiler);
}

/**
 * Whether a value of this type can take a property of that name. A type that says nothing takes any name: any, unknown, `object`,
 * and `{}`; so does an index signature. An object type takes the names it declares, a union takes what a member takes, and a
 * primitive takes none. An HTTP client's config declares no `onResponse`, so it does not take a route hook.
 */
function typeTakesProperty(type: Type, name: string, project: Project, compiler: AstCompiler, depth = 0): boolean {
  const nonNull = project.checker.getNonNullableType(type) ?? type;
  if ((nonNull.flags & (compiler.typeFlags.Any | compiler.typeFlags.Unknown | compiler.typeFlags.NonPrimitive)) !== 0) return true;
  if ((nonNull.flags & compiler.typeFlags.Union) !== 0) {
    return depth < MAX_TYPE_DEPTH && (nonNull as UnionType).getTypes().some((member) => typeTakesProperty(member, name, project, compiler, depth + 1));
  }
  if ((nonNull.flags & compiler.typeFlags.Object) === 0) return false;
  const declaresNothing = project.checker.getPropertiesOfType(nonNull).length === 0;
  return project.checker.getPropertyOfType(nonNull, name) !== undefined || project.checker.getIndexInfosOfType(nonNull).length > 0 || declaresNothing;
}

/** What the declared options parameter takes. With no declared type, it takes everything. */
export function optionAcceptor(declared: Type | undefined, project: Project, compiler: AstCompiler): OptionAcceptor {
  const accepts = (name: string) => declared === undefined || typeTakesProperty(declared, name, project, compiler);
  return { takes: accepts, takesAnyHandlerOrHook: declared === undefined || [...ROUTE_OPTION_HANDLERS].some(accepts) };
}
