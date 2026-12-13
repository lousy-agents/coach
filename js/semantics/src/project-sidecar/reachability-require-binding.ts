import type * as astns from "typescript/unstable/ast";

import type { ModuleBinding } from "./reachability-module-binding.js";

/** What a variable takes from a module by `const x = require("m")`: the whole module, named "=". */
export function requiredWhole(declaration: astns.Node, ast: typeof astns): ModuleBinding | undefined {
  return ast.isVariableDeclaration(declaration) ? requireBinding(declaration.initializer, "=", ast) : undefined;
}

/** What a name destructured from `require("m")` takes from the module: the property it names. */
export function destructuredRequire(element: astns.BindingElement, ast: typeof astns): ModuleBinding | undefined {
  const pattern = element.parent;
  const declaration = pattern.parent;
  if (!ast.isObjectBindingPattern(pattern) || !ast.isVariableDeclaration(declaration) || element.dotDotDotToken !== undefined) return undefined;
  const requested = element.propertyName ?? element.name;
  return requested !== undefined && ast.isIdentifier(requested) ? requireBinding(declaration.initializer, requested.text, ast) : undefined;
}

function requireBinding(initializer: astns.Expression | undefined, exported: string, ast: typeof astns): ModuleBinding | undefined {
  if (initializer === undefined || !ast.isCallExpression(initializer) || !ast.isIdentifier(initializer.expression) || initializer.expression.text !== "require") return undefined;
  const [module] = initializer.arguments;
  return module !== undefined && initializer.arguments.length === 1 && ast.isStringLiteral(module) ? { module, exported, reexport: false } : undefined;
}
