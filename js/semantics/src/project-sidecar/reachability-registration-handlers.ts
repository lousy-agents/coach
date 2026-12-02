import type * as astns from "typescript/unstable/ast";
import type { Project } from "typescript/unstable/sync";

import { isHandlerArgument } from "./reachability-handler-like.js";
import type { AstCompiler } from "./reachability-types.js";

/**
 * Every expression a route registration hands the search to enter: each handler-bearing argument after the path, with an array
 * literal read as its elements and a route-options object as its `handler` property. A value the search cannot take apart (an
 * array held in a variable, an object with no handler property) stays one expression, so it is counted as not searched and
 * never read as clean.
 */
export function registrationHandlers(call: astns.CallExpression, project: Project, compiler: AstCompiler): astns.Node[] {
  const handlers: astns.Node[] = [];
  call.arguments.forEach((argument, index) => {
    if (index === 0 || !isHandlerArgument(call, index, project, compiler)) return;
    handlers.push(...unitsOf(argument, project, compiler));
  });
  return handlers;
}

function unitsOf(argument: astns.Expression, project: Project, compiler: AstCompiler): astns.Node[] {
  const { ast } = compiler;
  if (ast.isArrayLiteralExpression(argument)) return [...argument.elements];
  if (ast.isIdentifier(argument)) return [...(declaredArrayElements(argument, project, compiler) ?? [argument])];
  if (!ast.isObjectLiteralExpression(argument)) return [argument];
  for (const property of argument.properties) {
    const handler = handlerProperty(property, compiler);
    if (handler !== undefined) return [handler];
  }
  return [argument];
}

/** The node that holds the handler when the property is named `handler`: its initializer, or the shorthand or method property itself. */
function handlerProperty(property: astns.ObjectLiteralElementLike, compiler: AstCompiler): astns.Node | undefined {
  const { ast } = compiler;
  if (ast.isSpreadAssignment(property) || !ast.isIdentifier(property.name) || property.name.text !== "handler") return undefined;
  if (ast.isPropertyAssignment(property)) return property.initializer;
  return property;
}

/** The elements of the array literal that a constant names, so a chain held in a variable is searched as its elements are. */
function declaredArrayElements(identifier: astns.Identifier, project: Project, compiler: AstCompiler): readonly astns.Node[] | undefined {
  const { ast } = compiler;
  const declaration = project.checker.getSymbolAtLocation(identifier)?.declarations?.[0]?.resolve(project);
  const initializer = declaration !== undefined && ast.isVariableDeclaration(declaration) ? declaration.initializer : undefined;
  return initializer !== undefined && ast.isArrayLiteralExpression(initializer) ? initializer.elements : undefined;
}
