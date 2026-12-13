import type * as astns from "typescript/unstable/ast";

import { withoutWrappers } from "./reachability-callable-value.js";
import { originOfName, type BindingOrigin, type OriginContext } from "./reachability-origin.js";

const EXPRESS_PACKAGE = "express";

/** What a name imported from express can be: the module itself (`import express from`, `import * as express from`, a `require`),
 * which is callable and holds Router; or a named export of it. */
const WHOLE_MODULE_EXPORTS: readonly string[] = ["default", "*", "="];

/** Whether a receiver is an Express application or router, read from where its binding comes from, or the search could not
 * tell because a chain of re-exports is longer than it follows. */
export type ExpressReceiver = "express" | "not_express" | "hop_cap";

/**
 * Whether the receiver of a route registration is an Express application or router, without express's types: a name that
 * a const holds the result of `express()` or `express.Router()` for, directly or through imports, re-exports and aliases, or
 * that call itself. What a name is called plays no part, only what it imports.
 */
export function expressReceiverOf(receiver: astns.Expression, context: OriginContext): ExpressReceiver {
  const { ast } = context.compiler;
  const value = withoutWrappers(receiver, context.compiler);
  if (ast.isCallExpression(value)) return verdictOf(expressCreation(value, context));
  if (!ast.isIdentifier(value)) return "not_express";
  const origin = originOfName(value, context);
  if (origin.kind === "hop_cap") return "hop_cap";
  if (origin.kind !== "value" || !ast.isCallExpression(origin.expression)) return "not_express";
  return verdictOf(expressCreation(origin.expression, context));
}

function verdictOf(creation: BindingOrigin | undefined): ExpressReceiver {
  if (creation === undefined) return "not_express";
  return creation.kind === "hop_cap" ? "hop_cap" : "express";
}

/**
 * The origin of what a call creates when it is `express(...)`, `express.Router(...)` or `Router(...)` of an express import: the
 * origin of the callee's binding, or undefined when the call is not one of those. A callee whose chain is too long is hop_cap.
 */
function expressCreation(call: astns.CallExpression, context: OriginContext): BindingOrigin | undefined {
  const { ast } = context.compiler;
  const callee = withoutWrappers(call.expression, context.compiler);
  if (ast.isIdentifier(callee)) return expressExport(originOfName(callee, context), (exported) => WHOLE_MODULE_EXPORTS.includes(exported) || exported === "Router");
  if (!ast.isPropertyAccessExpression(callee) || !ast.isIdentifier(callee.expression) || callee.name.text !== "Router") return undefined;
  return expressExport(originOfName(callee.expression, context), (exported) => WHOLE_MODULE_EXPORTS.includes(exported));
}

/** The origin when it is an export of express that accepts, hop_cap when the chain was too long, and otherwise undefined. */
function expressExport(origin: BindingOrigin, accepts: (exported: string) => boolean): BindingOrigin | undefined {
  if (origin.kind === "hop_cap") return origin;
  return origin.kind === "package" && origin.specifier === EXPRESS_PACKAGE && accepts(origin.exported) ? origin : undefined;
}
