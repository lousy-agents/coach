import type * as astns from "typescript/unstable/ast";

import type { AstCompiler } from "./reachability-types.js";

/** The properties of a route-options object that hold code a request runs: Fastify's handler and its lifecycle hooks. */
const ROUTE_OPTION_HANDLERS = new Set([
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
 * The nodes in a route-options object that hold a handler or a hook: each property named like one that the declared parameter can
 * take, with an array value read as its elements. A spread in an object that holds one is a node too, because what it spreads in
 * cannot be read. Empty when the object names none, as an HTTP client's config does not.
 */
export function routeOptionHandlers(options: astns.ObjectLiteralExpression, compiler: AstCompiler, takes: (name: string) => boolean): astns.Node[] {
  const holders: astns.Node[] = [];
  const spreads: astns.Node[] = [];
  for (const property of options.properties) {
    if (compiler.ast.isSpreadAssignment(property)) spreads.push(property);
    const holder = handlerHolder(property, compiler, takes);
    if (holder !== undefined) holders.push(...(compiler.ast.isArrayLiteralExpression(holder) ? holder.elements : [holder]));
  }
  return holders.length > 0 ? [...holders, ...spreads] : [];
}

function handlerHolder(property: astns.ObjectLiteralElementLike, compiler: AstCompiler, takes: (name: string) => boolean): astns.Node | undefined {
  const { ast } = compiler;
  if (ast.isSpreadAssignment(property) || !ast.isIdentifier(property.name)) return undefined;
  if (!ROUTE_OPTION_HANDLERS.has(property.name.text) || !takes(property.name.text)) return undefined;
  return ast.isPropertyAssignment(property) ? property.initializer : property;
}
