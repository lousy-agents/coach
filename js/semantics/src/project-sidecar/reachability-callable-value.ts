import type * as astns from "typescript/unstable/ast";
import type { Project, Type, TypeReference, UnionType } from "typescript/unstable/sync";

import type { AstCompiler } from "./reachability-types.js";

/** The operand behind parentheses, `as`, `satisfies`, `<T>` and `!`, which change the type a reader sees and not the value. */
export function withoutWrappers(expression: astns.Expression, compiler: AstCompiler): astns.Expression {
  const { ast } = compiler;
  let current = expression;
  while (
    ast.isParenthesizedExpression(current) ||
    ast.isAsExpression(current) ||
    ast.isSatisfiesExpression(current) ||
    ast.isTypeAssertion(current) ||
    ast.isNonNullExpression(current)
  ) {
    current = current.expression;
  }
  return current;
}

/** The array literal an expression is, or a const name was declared with. The checker types such a name as a union the native API
 * cannot take apart, so its declaration is the only place its elements can be read. */
export function arrayLiteralBehind(expression: astns.Expression, project: Project, compiler: AstCompiler): astns.ArrayLiteralExpression | undefined {
  const { ast } = compiler;
  if (ast.isArrayLiteralExpression(expression)) return expression;
  if (!ast.isIdentifier(expression)) return undefined;
  const declaration = project.checker.getSymbolAtLocation(expression)?.declarations?.[0]?.resolve(project);
  const initializer = declaration !== undefined && ast.isVariableDeclaration(declaration) ? declaration.initializer : undefined;
  return initializer !== undefined && ast.isArrayLiteralExpression(initializer) ? initializer : undefined;
}

/** How deep the readers follow names, elements and union members before they stop reading and say the value is unread. */
export const HANDLER_DEPTH_BOUND = 16;

/**
 * Whether a type is one a framework runs: it has a call signature, or it is an array or tuple with an element of such a type
 * (any element, for a tuple), or a union with such a member. `any`, `unknown` and an error type are not, and neither are
 * primitives and objects without a call signature. A type nested past the depth bound is read as unread.
 *
 * An array's element type is read through the number index, because an array-like value need not be a type reference, and the
 * checker's getTypeArguments panics on one that is not; it is asked only of an array or a tuple.
 */
export function isHandlerType(type: Type, project: Project, compiler: AstCompiler, depth = 0): boolean {
  if (depth > HANDLER_DEPTH_BOUND) return true;
  if ((type.flags & (compiler.typeFlags.Any | compiler.typeFlags.Unknown)) !== 0) return false;
  if (project.checker.getSignaturesOfType(type, compiler.signatureKind.Call).length > 0) return true;
  if ((type.flags & compiler.typeFlags.Union) !== 0) return (type as UnionType).getTypes().some((member) => isHandlerType(member, project, compiler, depth + 1));
  return elementTypesOf(type, project, compiler).some((element) => isHandlerType(element, project, compiler, depth + 1));
}

function elementTypesOf(type: Type, project: Project, compiler: AstCompiler): readonly Type[] {
  if (project.checker.isArrayType(type) || project.checker.isTupleType(type)) return project.checker.getTypeArguments(type as TypeReference);
  if (!project.checker.isArrayLikeType(type)) return [];
  const numberIndex = project.checker.getIndexInfosOfType(type).find((info) => (info.keyType.flags & compiler.typeFlags.NumberLike) !== 0);
  return numberIndex === undefined ? [] : [numberIndex.valueType];
}

/** Whether the value of an expression has a type a framework runs (see isHandlerType). */
export function hasHandlerType(expression: astns.Expression, project: Project, compiler: AstCompiler): boolean {
  const type = project.checker.getTypeAtLocation(expression);
  return type !== undefined && isHandlerType(type, project, compiler);
}

/** Whether a value typed as an array or tuple holds elements of a type a framework runs. */
export function arrayLikeHoldsCallable(expression: astns.Expression, project: Project, compiler: AstCompiler): boolean {
  const type = project.checker.getTypeAtLocation(expression);
  return type !== undefined && elementTypesOf(type, project, compiler).some((element) => isHandlerType(element, project, compiler, 1));
}
