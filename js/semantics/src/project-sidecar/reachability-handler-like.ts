import type * as astns from "typescript/unstable/ast";
import type { Project } from "typescript/unstable/sync";

import { containsDynamicImport } from "./reachability-dynamic.js";
import type { AstCompiler } from "./reachability-types.js";

/**
 * Whether the second argument can be a route handler: a function (an inline one, a named one, or the result of a call such as
 * middleware), a value the compiler cannot type, or an expression that resolves through a dynamic import. An object or a
 * literal is not, so a client call such as http.post("/x", { a: 1 }) is no route registration.
 */
export function isHandlerLike(handlerArg: astns.Expression, project: Project, compiler: AstCompiler): boolean {
  if (containsDynamicImport(handlerArg, compiler.ast)) return true;
  const type = project.checker.getTypeAtLocation(handlerArg);
  if (!type) return true;
  if ((type.flags & compiler.typeFlags.Any) !== 0) return true;
  return project.checker.getSignaturesOfType(type, compiler.signatureKind.Call).length > 0;
}
