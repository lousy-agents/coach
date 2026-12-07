import type * as astns from "typescript/unstable/ast";

import { enclosingImportDeclaration } from "./reachability-gaps.js";

/** The module a binding takes its value from, and the name it asks of it: "default" for a default import, "*" for a namespace
 * import and "=" for a whole `require`d module. */
export interface ModuleBinding {
  readonly module: astns.StringLiteral;
  readonly exported: string;
  /** Whether the binding is a re-export, which hands on another module's export without using it. */
  readonly reexport: boolean;
}

/**
 * What a declaration binds from another module, or "local" for an `export { name }` of a binding in the same file, or undefined
 * when the declaration is not an import, a re-export or a `require` of a string literal. A type-only import binds no value.
 */
export function moduleBindingOf(declaration: astns.Node, ast: typeof astns): ModuleBinding | "local" | undefined {
  if (ast.isImportSpecifier(declaration)) return importBinding(declaration, declaration.isTypeOnly, exportedName(declaration), ast);
  if (ast.isImportClause(declaration)) return importBinding(declaration, declaration.phaseModifier === ast.SyntaxKind.TypeKeyword, "default", ast);
  if (ast.isNamespaceImport(declaration)) return importBinding(declaration, false, "*", ast);
  if (ast.isImportEqualsDeclaration(declaration)) return importEqualsBinding(declaration, ast);
  if (ast.isExportSpecifier(declaration)) return exportBinding(declaration, ast);
  if (ast.isBindingElement(declaration)) return destructuredRequire(declaration, ast);
  if (ast.isVariableDeclaration(declaration)) return requireBinding(declaration.initializer, "=", ast);
  return undefined;
}

function exportedName(specifier: astns.ImportSpecifier | astns.ExportSpecifier): string {
  return (specifier.propertyName ?? specifier.name).text;
}

function importBinding(node: astns.Node, typeOnly: boolean, exported: string, ast: typeof astns): ModuleBinding | undefined {
  const declaration = enclosingImportDeclaration(node, ast);
  const clause = declaration?.importClause;
  const specifierTypeOnly = typeOnly || (clause !== undefined && clause.phaseModifier === ast.SyntaxKind.TypeKeyword);
  if (declaration === undefined || specifierTypeOnly || !ast.isStringLiteral(declaration.moduleSpecifier)) return undefined;
  return { module: declaration.moduleSpecifier, exported, reexport: false };
}

function importEqualsBinding(declaration: astns.ImportEqualsDeclaration, ast: typeof astns): ModuleBinding | undefined {
  const reference = declaration.moduleReference;
  if (declaration.isTypeOnly || !ast.isExternalModuleReference(reference) || !ast.isStringLiteral(reference.expression)) return undefined;
  return { module: reference.expression, exported: "=", reexport: false };
}

function exportBinding(specifier: astns.ExportSpecifier, ast: typeof astns): ModuleBinding | "local" | undefined {
  const declaration = specifier.parent.parent;
  if (!ast.isExportDeclaration(declaration) || specifier.isTypeOnly || declaration.isTypeOnly) return undefined;
  if (declaration.moduleSpecifier === undefined) return "local";
  return ast.isStringLiteral(declaration.moduleSpecifier) ? { module: declaration.moduleSpecifier, exported: exportedName(specifier), reexport: true } : undefined;
}

function destructuredRequire(element: astns.BindingElement, ast: typeof astns): ModuleBinding | undefined {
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
