import type * as astns from "typescript/unstable/ast";

import type { AstCompiler } from "./reachability-types.js";

/** The properties of a route-options object that hold code a request runs: Fastify's handler and its lifecycle hooks. */
export const ROUTE_OPTION_HANDLERS = new Set([
  "handler",
  "onRequest",
  "preParsing",
  "preValidation",
  "preHandler",
  "preSerialization",
  "onSend",
  "onResponse",
  "onError",
  "onTimeout",
  "onRequestAbort",
  "errorHandler",
]);

/**
 * What the declared options parameter positively declares: a property by name, and whether it declares any handler or hook. A
 * parameter that says nothing (any, unknown, `object`, `{}`, a `Record<string, unknown>`) declares none, so it is no evidence that
 * the argument is route options rather than a request body.
 */
export interface OptionAcceptor {
  declares(name: string): boolean;
  declaresAnyHandlerOrHook: boolean;
}

/**
 * The nodes in a route-options object that hold a handler or a hook, with an array value read as its elements. An object that names
 * `handler` is plainly route options, so each hook it names counts whatever the parameter declares. Without a `handler`, a hook
 * counts only where the parameter declares it. A spread is a node too, because what it spreads in cannot be read: when the object
 * holds a handler or a hook, or when the parameter declares one. Empty when none of that holds, as for an HTTP client's body.
 */
export function routeOptionHandlers(options: astns.ObjectLiteralExpression, compiler: AstCompiler, accepts: OptionAcceptor): astns.Node[] {
  const namesHandler = options.properties.some(
    (property) => propertyNameText(property, compiler) === "handler" && !holdsLiteralValue(property, compiler),
  );
  const holders: astns.Node[] = [];
  const spreads: astns.Node[] = [];
  for (const property of options.properties) {
    if (compiler.ast.isSpreadAssignment(property)) spreads.push(property);
    const holder = handlerHolder(property, compiler, namesHandler || accepts.declares(propertyNameText(property, compiler) ?? ""));
    if (holder !== undefined) holders.push(...(compiler.ast.isArrayLiteralExpression(holder) ? holder.elements : [holder]));
  }
  if (holders.length > 0) return [...holders, ...spreads];
  return accepts.declaresAnyHandlerOrHook ? spreads : [];
}

function propertyNameText(property: astns.ObjectLiteralElementLike, compiler: AstCompiler): string | undefined {
  const { ast } = compiler;
  if (ast.isSpreadAssignment(property)) return undefined;
  return ast.isIdentifier(property.name) || ast.isStringLiteral(property.name) ? property.name.text : undefined;
}

function handlerHolder(property: astns.ObjectLiteralElementLike, compiler: AstCompiler, counts: boolean): astns.Node | undefined {
  const name = propertyNameText(property, compiler);
  if (name === undefined || !ROUTE_OPTION_HANDLERS.has(name) || !counts || holdsLiteralValue(property, compiler)) return undefined;
  return compiler.ast.isPropertyAssignment(property) ? property.initializer : property;
}

/** A property written with a literal value can never be the function a handler is, so it names no handler whatever its key. */
function holdsLiteralValue(property: astns.ObjectLiteralElementLike, compiler: AstCompiler): boolean {
  const { ast } = compiler;
  if (!ast.isPropertyAssignment(property)) return false;
  const value = property.initializer;
  return ast.isStringLiteral(value) || ast.isNoSubstitutionTemplateLiteral(value) || ast.isNumericLiteral(value) || ast.isObjectLiteralExpression(value);
}
