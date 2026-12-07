import type * as astns from "typescript/unstable/ast";
import type { Project } from "typescript/unstable/sync";

import { resolveTarget } from "./edges-resolve.js";
import { RESOLUTION_SNAPSHOT } from "./protocol.js";
import type { AstCompiler } from "./reachability-types.js";
import { firstDynamicImport } from "./reachability-dynamic.js";
import {
  GAP_DYNAMIC_IMPORT,
  GAP_TYPE_ONLY,
  GAP_UNRESOLVED_TYPE,
} from "./reachability-registry.js";
import type { ProjectSnapshot } from "./vfs.js";

export type GapKind = "type_only" | "unresolved_external" | "dynamic_import";

export function gapDiagnosticInfo(gap: GapKind): { code: string; message: string } {
  switch (gap) {
    case "type_only":
      return {
        code: GAP_TYPE_ONLY,
        message: "call target resolves through a type-only import binding, so further reachability from here is unverified",
      };
    case "dynamic_import":
      return {
        code: GAP_DYNAMIC_IMPORT,
        message: "call target is bound through a dynamic import, so it cannot be statically added as a reachability sink",
      };
    case "unresolved_external":
      return {
        code: GAP_UNRESOLVED_TYPE,
        message:
          "call target resolves through an import that did not resolve within the snapshot, so further reachability from here is unverified",
      };
  }
}

// A symbol with no local import (e.g. an ambient global like `console`
// that resolves to no declaration at all under this snapshot's lib set)
// is not a gap -- there is nothing to extend from, so it is silently
// ignored rather than misreported as an unresolved import.
export function classifyCalleeGap(
  call: astns.CallExpression,
  project: Project,
  snapshot: ProjectSnapshot,
  compiler: AstCompiler,
): GapKind | undefined {
  const { ast } = compiler;
  const baseIdent = leftmostIdentifier(call.expression, ast);
  const declNode = baseIdent && project.checker.getSymbolAtLocation(baseIdent)?.declarations?.[0]?.resolve(project);
  if (declNode && isTypeOnlyImport(declNode, ast)) return "type_only";
  if (dynamicImportBehind(call, project, ast)) return "dynamic_import";
  if (!declNode) return undefined;

  const importDecl = enclosingImportDeclaration(declNode, ast);
  if (!importDecl || !ast.isStringLiteral(importDecl.moduleSpecifier)) return undefined;
  const fromVirtualPath = importDecl.getSourceFile().path;
  const target = resolveTarget(project, importDecl.moduleSpecifier, importDecl.moduleSpecifier.text, snapshot, fromVirtualPath, true);
  return target.resolution === RESOLUTION_SNAPSHOT ? undefined : "unresolved_external";
}

function isTypeOnlyImport(declNode: astns.Node, ast: typeof astns): boolean {
  if (ast.isImportSpecifier(declNode)) return declNode.isTypeOnly;
  return ast.isImportClause(declNode) && declNode.phaseModifier === ast.SyntaxKind.TypeKeyword;
}

/**
 * The import() call a dynamic-import gap on call belongs to: the one in the initializer of the variable the callee is reached
 * through, or, when that initializer holds none, the one behind the variable it reads (`const m = await lazy`), through any
 * number of such variables. A name destructured from a declaration is reached through that declaration. A gap at that
 * import() and one at a call through its result are then one gap, counted once.
 */
export function dynamicImportBehind(call: astns.CallExpression, project: Project, ast: typeof astns): astns.CallExpression | undefined {
  const visited = new Set<astns.Node>();
  let expression: astns.Expression = call.expression;
  for (;;) {
    const base = bindingBase(expression, ast);
    const declNode = base && project.checker.getSymbolAtLocation(base)?.declarations?.[0]?.resolve(project);
    const declaration = declNode && enclosingVariableDeclaration(declNode, ast);
    if (!declaration?.initializer || visited.has(declaration)) return undefined;
    visited.add(declaration);
    const found = firstDynamicImport(declaration.initializer, ast);
    if (found) return found;
    expression = declaration.initializer;
  }
}

/** The identifier an expression reads its value through: past member access, parentheses, await and a non-null assertion. */
function bindingBase(expr: astns.Expression, ast: typeof astns): astns.Identifier | undefined {
  let cur: astns.Expression = expr;
  while (
    ast.isPropertyAccessExpression(cur) ||
    ast.isParenthesizedExpression(cur) ||
    ast.isAwaitExpression(cur) ||
    ast.isNonNullExpression(cur)
  ) {
    cur = cur.expression;
  }
  return ast.isIdentifier(cur) ? cur : undefined;
}

function enclosingVariableDeclaration(declNode: astns.Node, ast: typeof astns): astns.VariableDeclaration | undefined {
  let cur: astns.Node = declNode;
  while (ast.isBindingElement(cur) || ast.isObjectBindingPattern(cur) || ast.isArrayBindingPattern(cur)) cur = cur.parent;
  return ast.isVariableDeclaration(cur) ? cur : undefined;
}

export function leftmostIdentifier(expr: astns.Expression, ast: typeof astns): astns.Identifier | undefined {
  let cur: astns.Expression = expr;
  while (ast.isPropertyAccessExpression(cur)) cur = cur.expression;
  return ast.isIdentifier(cur) ? cur : undefined;
}

export function enclosingImportDeclaration(node: astns.Node, ast: typeof astns): astns.ImportDeclaration | undefined {
  let cur: astns.Node | undefined = node;
  while (cur && !ast.isSourceFile(cur)) {
    if (ast.isImportDeclaration(cur)) return cur;
    cur = cur.parent;
  }
  return undefined;
}
