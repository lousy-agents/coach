import type * as astns from "typescript/unstable/ast";
import type { Project } from "typescript/unstable/sync";

import { enclosingImportDeclaration, leftmostIdentifier } from "./reachability-gaps.js";
import { resolveTarget } from "./edges-resolve.js";
import { isBareSpecifier, isDependencySpecifier } from "./reachability-dependency.js";
import { RESOLUTION_SNAPSHOT } from "./protocol.js";
import type { AstCompiler } from "./reachability-types.js";
import type { ProjectSnapshot } from "./vfs.js";

/** What a call's callee was imported from: the specifier as written, and the file that wrote it. */
interface ImportedFrom {
  specifier: string;
  fromVirtualPath: string;
  /** The import declaration to resolve, which a `require` does not have. */
  declaration?: astns.ImportDeclaration;
}

/**
 * A call whose callee is imported from a package is middleware this search has no business entering, and a call to a
 * function declared in the project is not. A call is to a package only when its specifier is positively one: a Node
 * built-in, or a dependency that a package.json governing the file lists. An import that is neither is first-party code
 * whose location was not resolved (a path alias with no `paths`, say), and a dependency that resolves to first-party source
 * is that source, so both are handled as a relative import is.
 */
export function isCallToPackage(call: astns.CallExpression, project: Project, snapshot: ProjectSnapshot, compiler: AstCompiler): boolean {
  const imported = importedFrom(call, project, compiler.ast);
  if (imported === undefined || !isBareSpecifier(imported.specifier)) return false;
  if (resolvesToFirstPartySource(imported, project, snapshot, compiler.ast)) return false;
  return isDependencySpecifier(imported.specifier, imported.fromVirtualPath, snapshot);
}

function importedFrom(call: astns.CallExpression, project: Project, ast: typeof astns): ImportedFrom | undefined {
  const binding = leftmostIdentifier(call.expression, ast);
  const declaration = binding && project.checker.getSymbolAtLocation(binding)?.declarations?.[0]?.resolve(project);
  if (declaration === undefined) return undefined;
  const importDeclaration = enclosingImportDeclaration(declaration, ast);
  if (importDeclaration !== undefined) {
    return ast.isStringLiteral(importDeclaration.moduleSpecifier)
      ? { specifier: importDeclaration.moduleSpecifier.text, fromVirtualPath: importDeclaration.getSourceFile().path, declaration: importDeclaration }
      : undefined;
  }
  return requiredFrom(declaration, ast);
}

function requiredFrom(declaration: astns.Node, ast: typeof astns): ImportedFrom | undefined {
  const variable = enclosingVariableDeclaration(declaration, ast);
  const initializer = variable?.initializer;
  if (variable === undefined || initializer === undefined || !ast.isCallExpression(initializer) || !ast.isIdentifier(initializer.expression) || initializer.expression.text !== "require") return undefined;
  const specifier = initializer.arguments[0];
  return specifier !== undefined && ast.isStringLiteral(specifier) ? { specifier: specifier.text, fromVirtualPath: variable.getSourceFile().path } : undefined;
}

function enclosingVariableDeclaration(node: astns.Node, ast: typeof astns): astns.VariableDeclaration | undefined {
  let current: astns.Node | undefined = node;
  while (current !== undefined && !ast.isSourceFile(current)) {
    if (ast.isVariableDeclaration(current)) return current;
    current = current.parent;
  }
  return undefined;
}

/**
 * A dependency whose declarations the snapshot holds only as `.d.ts` files is still a package. One that resolves to source
 * in the snapshot, a workspace package or a path alias, is the project's own code.
 */
function resolvesToFirstPartySource(imported: ImportedFrom, project: Project, snapshot: ProjectSnapshot, ast: typeof astns): boolean {
  const { declaration } = imported;
  if (declaration === undefined || !ast.isStringLiteral(declaration.moduleSpecifier)) return false;
  const target = resolveTarget(project, declaration.moduleSpecifier, imported.specifier, snapshot, imported.fromVirtualPath, true);
  return target.resolution === RESOLUTION_SNAPSHOT && !/\.d\.[cm]?ts$/.test(target.to);
}
