import type * as astns from "typescript/unstable/ast";
import type { Project } from "typescript/unstable/sync";

import { isHandlerArgument } from "./reachability-handler-like.js";
import { holdsFunction } from "./reachability-holds-function.js";
import { optionAcceptor } from "./reachability-option-types.js";
import { writtenParameterType, writtenParameterTypeNode } from "./reachability-written-type.js";
import { routeOptionHandlers, type RegistrationUnit } from "./reachability-route-options.js";
import type { AstCompiler } from "./reachability-types.js";

/**
 * Every expression a route registration hands the search to enter: each handler-bearing argument after the path, with an array
 * literal read as its elements and a route-options object as its handler and hook properties. A value the search cannot take
 * apart (an array held in a variable, a value typed any, an object that names no handler) stays one expression, so it is counted
 * as not searched and never read as clean; a hook or spread in route options it did not read is a bound, and says so.
 */
export function registrationHandlers(call: astns.CallExpression, project: Project, compiler: AstCompiler): RegistrationUnit[] {
  const handlers: RegistrationUnit[] = [];
  call.arguments.forEach((argument, index) => {
    if (index === 0) return;
    if (compiler.ast.isObjectLiteralExpression(argument)) handlers.push(...optionsUnits(call, index, argument, project, compiler));
    else if (isHandlerArgument(call, index, project, compiler)) handlers.push(...unitsOf(argument, compiler));
  });
  return handlers;
}

function unitsOf(argument: astns.Expression, compiler: AstCompiler): RegistrationUnit[] {
  const nodes = compiler.ast.isArrayLiteralExpression(argument) ? [...argument.elements] : [argument];
  return nodes.map((node) => ({ node }));
}

function optionsUnits(call: astns.CallExpression, index: number, options: astns.ObjectLiteralExpression, project: Project, compiler: AstCompiler): RegistrationUnit[] {
  const accepts = optionAcceptor(writtenParameterType(call, index, project, compiler), writtenParameterTypeNode(call, index, project), project, compiler);
  const units = routeOptionHandlers(options, compiler, accepts, (property) => holdsFunction(property, project, compiler), true);
  if (units.length > 0) return units;
  return isHandlerArgument(call, index, project, compiler) ? [{ node: options }] : [];
}
