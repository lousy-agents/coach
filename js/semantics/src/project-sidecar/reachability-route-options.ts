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

/** What the declared options parameter takes: a property by name, and whether it takes any handler or hook at all. */
export interface OptionAcceptor {
  takes(name: string): boolean;
  takesAnyHandlerOrHook: boolean;
}

/**
 * The nodes in a route-options object that hold a handler or a hook: each property named like one that the declared parameter can
 * take (`handler` is always one), with an array value read as its elements. A spread is a node too, because what it spreads in
 * cannot be read: when the object holds a handler or a hook, or when the declared parameter can take one. Empty when the object
 * names none and the parameter takes none, as an HTTP client's config does.
 */
export function routeOptionHandlers(options: astns.ObjectLiteralExpression, compiler: AstCompiler, accepts: OptionAcceptor): astns.Node[] {
  const holders: astns.Node[] = [];
  const spreads: astns.Node[] = [];
  for (const property of options.properties) {
    if (compiler.ast.isSpreadAssignment(property)) spreads.push(property);
    const holder = handlerHolder(property, compiler, accepts);
    if (holder !== undefined) holders.push(...(compiler.ast.isArrayLiteralExpression(holder) ? holder.elements : [holder]));
  }
  if (holders.length > 0) return [...holders, ...spreads];
  return accepts.takesAnyHandlerOrHook ? spreads : [];
}

function propertyNameText(property: astns.ObjectLiteralElementLike, compiler: AstCompiler): string | undefined {
  const { ast } = compiler;
  if (ast.isSpreadAssignment(property)) return undefined;
  return ast.isIdentifier(property.name) || ast.isStringLiteral(property.name) ? property.name.text : undefined;
}

function handlerHolder(property: astns.ObjectLiteralElementLike, compiler: AstCompiler, accepts: OptionAcceptor): astns.Node | undefined {
  const name = propertyNameText(property, compiler);
  if (name === undefined || !ROUTE_OPTION_HANDLERS.has(name) || (name !== "handler" && !accepts.takes(name))) return undefined;
  return compiler.ast.isPropertyAssignment(property) ? property.initializer : property;
}
