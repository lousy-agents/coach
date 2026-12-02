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
 * What the declared options parameter says about the hooks it can carry. A parameter that says nothing (any, unknown, `object`,
 * `{}`, a `Record<string, unknown>`) declares none, so it is no evidence that the argument is route options rather than a request
 * body.
 */
export interface OptionAcceptor {
  /** The written type itself names the hook, so the search follows it. */
  lists(name: string): boolean;
  /** The type reaches the hook some other way, which the search does not read. */
  declares(name: string): boolean;
  declaresAnyHandlerOrHook: boolean;
}

/** A node a route registration hands the search; bound when the search could not read what it stands for and says so instead. */
export interface RegistrationUnit {
  node: astns.Node;
  bound?: boolean;
}

/**
 * The nodes in a route-options object that hold a handler or a hook. An object that names a `handler` holding a function is
 * plainly route options, so each function-valued hook it names is followed. Without one, a hook is followed only where the
 * written parameter type lists it. Any other hook, and any spread, is a bound: the search did not read it. Before the call is known
 * to be a registration, a hook counts only where the parameter reaches it; once it is one, every hook and spread in its options
 * is a bound at the least.
 */
export function routeOptionHandlers(
  options: astns.ObjectLiteralExpression,
  compiler: AstCompiler,
  accepts: OptionAcceptor,
  holdsFunction: (property: astns.ObjectLiteralElementLike) => boolean,
  registrationDecided: boolean,
): RegistrationUnit[] {
  const namesHandler = options.properties.some((property) => propertyNameText(property, compiler) === "handler" && holdsFunction(property));
  const read: RegistrationUnit[] = [];
  const bounds: RegistrationUnit[] = [];
  for (const property of options.properties) {
    if (compiler.ast.isSpreadAssignment(property)) {
      bounds.push({ node: property, bound: true });
      continue;
    }
    const name = propertyNameText(property, compiler);
    if (name === undefined || !ROUTE_OPTION_HANDLERS.has(name) || !holdsFunction(property)) continue;
    if (namesHandler || accepts.lists(name)) read.push(...followedNodes(property, compiler).map((node) => ({ node })));
    else if (registrationDecided || accepts.declares(name)) bounds.push({ node: property, bound: true });
  }
  const spreadsCount = registrationDecided || read.length > 0 || bounds.some((unit) => !compiler.ast.isSpreadAssignment(unit.node)) || accepts.declaresAnyHandlerOrHook;
  return spreadsCount ? [...read, ...bounds] : [];
}

export function propertyNameText(property: astns.ObjectLiteralElementLike, compiler: AstCompiler): string | undefined {
  const { ast } = compiler;
  if (ast.isSpreadAssignment(property)) return undefined;
  return ast.isIdentifier(property.name) || ast.isStringLiteral(property.name) ? property.name.text : undefined;
}

function followedNodes(property: astns.ObjectLiteralElementLike, compiler: AstCompiler): astns.Node[] {
  const holder = compiler.ast.isPropertyAssignment(property) ? property.initializer : property;
  return compiler.ast.isArrayLiteralExpression(holder) ? [...holder.elements] : [holder];
}
