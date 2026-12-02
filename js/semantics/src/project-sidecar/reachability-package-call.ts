import type * as astns from "typescript/unstable/ast";
import type { Project } from "typescript/unstable/sync";

import { classifyCalleeGap, enclosingImportDeclaration, leftmostIdentifier } from "./reachability-gaps.js";
import type { AstCompiler } from "./reachability-types.js";
import { VIRTUAL_ROOT, type ProjectSnapshot } from "./vfs.js";

/**
 * A call whose callee is imported from a package (`express.json()`, `cors()`), or bound by `require` of one, is
 * middleware this search has no business entering. A call to a function declared in the project is not. A package
 * is an import that does not resolve into the project, or that resolves into the node_modules mirror of a package
 * the snapshot carries.
 */
export function isCallToPackage(call: astns.CallExpression, project: Project, snapshot: ProjectSnapshot, compiler: AstCompiler): boolean {
  if (classifyCalleeGap(call, project, snapshot, compiler) === "unresolved_external") return true;
  const { ast } = compiler;
  const binding = leftmostIdentifier(call.expression, ast);
  const declaration = binding && project.checker.getSymbolAtLocation(binding)?.declarations?.[0]?.resolve(project);
  if (declaration === undefined) return false;
  return isMirroredPackageImport(declaration, project, ast) || isRequiredBinding(declaration, ast);
}

function isMirroredPackageImport(declaration: astns.Node, project: Project, ast: typeof astns): boolean {
  const importDeclaration = enclosingImportDeclaration(declaration, ast);
  if (!importDeclaration || !ast.isStringLiteral(importDeclaration.moduleSpecifier)) return false;
  const target = project.checker.getSymbolAtLocation(importDeclaration.moduleSpecifier)?.declarations?.[0]?.path;
  return target !== undefined && target.startsWith(`${VIRTUAL_ROOT}/node_modules/`);
}

function isRequiredBinding(declaration: astns.Node, ast: typeof astns): boolean {
  const initializer = ast.isVariableDeclaration(declaration) ? declaration.initializer : undefined;
  return initializer !== undefined && isBareRequire(initializer, ast);
}

function isBareRequire(expression: astns.Expression, ast: typeof astns): boolean {
  if (!ast.isCallExpression(expression) || !ast.isIdentifier(expression.expression) || expression.expression.text !== "require") return false;
  const specifier = expression.arguments[0];
  return specifier !== undefined && ast.isStringLiteral(specifier) && !specifier.text.startsWith(".") && !specifier.text.startsWith("/");
}
