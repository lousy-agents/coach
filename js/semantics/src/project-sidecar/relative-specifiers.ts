import type * as astns from "typescript/unstable/ast";

import { isRelativeSpecifier } from "./resolve.js";
import { isTypeOnlyExportDeclaration, isTypeOnlyImportClause } from "./type-only.js";

/** The relative module specifiers a source file loads as values: an import, a re-export, an import-equals require, a require call or a dynamic import. A type-only import loads nothing. */
export function relativeSpecifiers(sourceFile: astns.SourceFile, ast: typeof astns): string[] {
  const specifiers: string[] = [];
  const visit = (node: astns.Node): void => {
    const specifier = valueSpecifierOf(node, ast);
    if (specifier !== undefined && isRelativeSpecifier(specifier)) specifiers.push(specifier);
    node.forEachChild(visit);
  };
  visit(sourceFile);
  return specifiers;
}

function valueSpecifierOf(node: astns.Node, ast: typeof astns): string | undefined {
  if (ast.isImportDeclaration(node)) {
    return isTypeOnlyImportClause(node.importClause, ast) ? undefined : literalText(node.moduleSpecifier, ast);
  }
  if (ast.isExportDeclaration(node)) {
    return node.moduleSpecifier === undefined || isTypeOnlyExportDeclaration(node, ast) ? undefined : literalText(node.moduleSpecifier, ast);
  }
  if (ast.isImportEqualsDeclaration(node)) {
    return node.isTypeOnly || !ast.isExternalModuleReference(node.moduleReference) ? undefined : literalText(node.moduleReference.expression, ast);
  }
  if (ast.isCallExpression(node) && isModuleLoad(node, ast)) return literalText(node.arguments[0], ast);
  return undefined;
}

function isModuleLoad(call: astns.CallExpression, ast: typeof astns): boolean {
  if (call.arguments[0] === undefined) return false;
  if (call.expression.kind === ast.SyntaxKind.ImportKeyword) return true;
  return ast.isIdentifier(call.expression) && call.expression.text === "require";
}

function literalText(node: astns.Node | undefined, ast: typeof astns): string | undefined {
  if (node === undefined) return undefined;
  return ast.isStringLiteral(node) || ast.isNoSubstitutionTemplateLiteral(node) ? node.text : undefined;
}
