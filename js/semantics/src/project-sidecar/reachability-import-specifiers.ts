import type * as astns from "typescript/unstable/ast";

/** The module a top-level statement brings in: an import, an import-equals require, a re-export (`export … from`), or a
 * variable initialised with a CommonJS require. A barrel that re-exports a framework imports it as surely as a file that
 * uses it directly. */
export function importedModuleSpecifier(statement: astns.Statement, ast: typeof astns): astns.StringLiteral | undefined {
  if ((ast.isImportDeclaration(statement) || ast.isExportDeclaration(statement)) && statement.moduleSpecifier && ast.isStringLiteral(statement.moduleSpecifier)) {
    return statement.moduleSpecifier;
  }
  if (ast.isVariableStatement(statement)) {
    return requiredModule(statement, ast);
  }
  if (
    ast.isImportEqualsDeclaration(statement) &&
    ast.isExternalModuleReference(statement.moduleReference) &&
    ast.isStringLiteral(statement.moduleReference.expression)
  ) {
    return statement.moduleReference.expression;
  }
  return undefined;
}

function requiredModule(statement: astns.VariableStatement, ast: typeof astns): astns.StringLiteral | undefined {
  for (const declaration of statement.declarationList.declarations) {
    const init = declaration.initializer;
    if (
      init &&
      ast.isCallExpression(init) &&
      ast.isIdentifier(init.expression) &&
      init.expression.text === "require" &&
      init.arguments.length === 1 &&
      ast.isStringLiteral(init.arguments[0])
    ) {
      return init.arguments[0];
    }
  }
  return undefined;
}
