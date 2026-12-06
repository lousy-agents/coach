import type * as astns from "typescript/unstable/ast";
import type { Project } from "typescript/unstable/sync";

import { resolveTarget, type SpecifierNode } from "./edges-resolve.js";
import { RESOLUTION_SNAPSHOT } from "./protocol.js";
import { isDependencySpecifier } from "./reachability-dependency.js";
import { isTypeOnlyExportDeclaration, isTypeOnlyImportClause } from "./type-only.js";
import { toVirtualPath, type ProjectSnapshot } from "./vfs.js";

/** Bun's own modules, which #1265's dependency check does not cover (it knows Node built-ins only). */
const BUN_PREFIX = "bun:";

interface StaticImport {
  file?: astns.SourceFile;
  unestablished?: SpecifierNode;
}

export function staticImportOf(
  node: astns.Node,
  sf: astns.SourceFile,
  project: Project,
  snapshot: ProjectSnapshot,
  ast: typeof astns,
): StaticImport {
  const specifier = staticModuleSpecifier(node, ast);
  if (!specifier) return {};
  const target = resolveTarget(project, specifier, specifier.text, snapshot, sf.path, true);
  if (target.resolution === RESOLUTION_SNAPSHOT) {
    return { file: project.program.getSourceFile(toVirtualPath(target.to.slice("file:".length))) };
  }
  const established = specifier.text.startsWith(BUN_PREFIX) || isDependencySpecifier(specifier.text, sf.path, snapshot);
  return established || carriesNoValue(node, ast) ? {} : { unestablished: specifier };
}

/** An import or re-export marked type-only is erased, so it loads nothing at run time. */
function carriesNoValue(node: astns.Node, ast: typeof astns): boolean {
  if (ast.isImportDeclaration(node)) return isTypeOnlyImportClause(node.importClause, ast);
  if (ast.isExportDeclaration(node)) return isTypeOnlyExportDeclaration(node, ast);
  return ast.isImportEqualsDeclaration(node) && node.isTypeOnly;
}

/** The module specifier of an import or export declaration, of an `import x = require(...)`, or of a `require("...")` call
 * with one string literal argument. A require of any other value is not followed. */
function staticModuleSpecifier(node: astns.Node, ast: typeof astns): SpecifierNode | undefined {
  let specifier: astns.Node | undefined;
  if (ast.isImportDeclaration(node) || ast.isExportDeclaration(node)) specifier = node.moduleSpecifier;
  else if (ast.isImportEqualsDeclaration(node) && ast.isExternalModuleReference(node.moduleReference)) specifier = node.moduleReference.expression;
  else if (isLiteralRequire(node, ast)) specifier = node.arguments[0];
  return specifier && ast.isStringLiteral(specifier) ? specifier : undefined;
}

function isLiteralRequire(node: astns.Node, ast: typeof astns): node is astns.CallExpression {
  return ast.isCallExpression(node) && ast.isIdentifier(node.expression) && node.expression.text === "require" && node.arguments.length === 1;
}
