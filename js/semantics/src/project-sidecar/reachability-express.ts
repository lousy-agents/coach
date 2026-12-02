import type * as astns from "typescript/unstable/ast";
import type { Project } from "typescript/unstable/sync";

import { VIRTUAL_ROOT } from "./vfs.js";

const EXPRESS_TYPE_PACKAGES = ["express", "@types/express", "@types/express-serve-static-core", "express-serve-static-core"];

/**
 * Whether the expression's type is declared by Express itself, which makes it an application, a router or a route
 * whatever it is called. It is only known when the declarations are in the snapshot's node_modules mirror, the same
 * condition the sink match has; otherwise the type is unresolved and the answer is no.
 */
export function isExpressTyped(expression: astns.Expression, project: Project): boolean {
  const declaringPath = project.checker.getTypeAtLocation(expression)?.getSymbol()?.declarations?.[0]?.path;
  return declaringPath !== undefined && EXPRESS_TYPE_PACKAGES.some((name) => declaringPath.startsWith(`${VIRTUAL_ROOT}/node_modules/${name}/`));
}

/**
 * A router or an application, which can be mounted on a path: it has a `use` method, which a handler type
 * (`Handler`, `RequestHandler`) and a request type do not.
 */
export function isExpressRouter(expression: astns.Expression, project: Project): boolean {
  if (!isExpressTyped(expression, project)) return false;
  const type = project.checker.getTypeAtLocation(expression);
  return type !== undefined && project.checker.getPropertyOfType(type, "use") !== undefined;
}
