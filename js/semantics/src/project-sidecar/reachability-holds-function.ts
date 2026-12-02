import type * as astns from "typescript/unstable/ast";
import type { Project } from "typescript/unstable/sync";

import { containsDynamicImport } from "./reachability-dynamic.js";
import { acceptsFunction } from "./reachability-parameter-type.js";
import type { AstCompiler } from "./reachability-types.js";

const MAX_VALUE_DEPTH = 4;

/**
 * Whether a property of a route-options object holds a function, a list of them, or a value the compiler cannot type. A constant
 * or a nested literal is read through to what it holds, because without library types an array is no array type and every object
 * reads as array-like. A string, a number, a list of strings, or an object with no function in it holds none.
 */
export function holdsFunction(property: astns.ObjectLiteralElementLike, project: Project, compiler: AstCompiler): boolean {
  const { ast } = compiler;
  if (ast.isMethodDeclaration(property)) return true;
  const value = ast.isShorthandPropertyAssignment(property) ? property.name : ast.isPropertyAssignment(property) ? property.initializer : undefined;
  return value !== undefined && ast.isExpression(value) && valueHoldsFunction(value, project, compiler, 0);
}

function valueHoldsFunction(value: astns.Expression, project: Project, compiler: AstCompiler, depth: number): boolean {
  const { ast } = compiler;
  if (depth >= MAX_VALUE_DEPTH || containsDynamicImport(value, ast)) return true;
  if (ast.isParenthesizedExpression(value) || ast.isAsExpression(value) || ast.isNonNullExpression(value)) return valueHoldsFunction(value.expression, project, compiler, depth + 1);
  if (ast.isArrayLiteralExpression(value)) return value.elements.some((element) => valueHoldsFunction(element, project, compiler, depth + 1));
  if (ast.isObjectLiteralExpression(value)) return value.properties.some((property) => propertyHoldsFunction(property, project, compiler, depth + 1));
  if (ast.isIdentifier(value)) {
    const initializer = constantInitializer(value, project, compiler);
    if (initializer !== undefined) return valueHoldsFunction(initializer, project, compiler, depth + 1);
  }
  return typeHoldsFunction(value, project, compiler);
}

function propertyHoldsFunction(property: astns.ObjectLiteralElementLike, project: Project, compiler: AstCompiler, depth: number): boolean {
  const { ast } = compiler;
  if (ast.isMethodDeclaration(property) || ast.isSpreadAssignment(property)) return true;
  const value = ast.isShorthandPropertyAssignment(property) ? property.name : ast.isPropertyAssignment(property) ? property.initializer : undefined;
  return value !== undefined && ast.isExpression(value) && valueHoldsFunction(value, project, compiler, depth);
}

function constantInitializer(identifier: astns.Identifier, project: Project, compiler: AstCompiler): astns.Expression | undefined {
  const declaration = project.checker.getSymbolAtLocation(identifier)?.declarations?.[0]?.resolve(project);
  return declaration !== undefined && compiler.ast.isVariableDeclaration(declaration) ? declaration.initializer : undefined;
}

function typeHoldsFunction(value: astns.Expression, project: Project, compiler: AstCompiler): boolean {
  const type = project.checker.getTypeAtLocation(value);
  if (!type) return false;
  if ((type.flags & (compiler.typeFlags.Any | compiler.typeFlags.Unknown)) !== 0) return true;
  return acceptsFunction(type, project, compiler) || project.checker.isArrayType(type);
}
