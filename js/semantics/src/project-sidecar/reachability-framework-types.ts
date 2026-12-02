import type * as astns from "typescript/unstable/ast";
import type { Project } from "typescript/unstable/sync";

import type { ReachabilityAccumulator } from "./reachability-accumulator.js";
import { FRAMEWORK_TYPES_UNAVAILABLE, REACHABILITY_FRAMEWORK_PACKAGES } from "./reachability-registry.js";
import type { AstCompiler } from "./reachability-types.js";
import type { ProjectSnapshot } from "./vfs.js";

/**
 * Raises one FRAMEWORK_TYPES_UNAVAILABLE diagnostic per registry framework package that sf imports without its types
 * resolving. Route and sink recognition both read the checker's types, so without them the search sees no route and no
 * sink and would otherwise report nothing at all.
 */
export function recordUnavailableFrameworkTypes(
  sf: astns.SourceFile,
  project: Project,
  snapshot: ProjectSnapshot,
  acc: ReachabilityAccumulator,
  compiler: AstCompiler,
): void {
  for (const statement of sf.statements) {
    const specifier = importedModuleSpecifier(statement, compiler.ast);
    if (!specifier) continue;
    const framework = registryFrameworkOf(specifier.text);
    if (!framework) continue;
    if (frameworkTypesResolved(specifier, framework, project, compiler)) continue;
    acc.recordPackageGap(
      FRAMEWORK_TYPES_UNAVAILABLE,
      `types for ${framework.packageName} were not available to the scan (imported by ${snapshot.toRepoPath(sf.path) ?? sf.fileName}); ${framework.unsearched}`,
      framework.packageName,
      sf,
      snapshot,
    );
  }
}

export function importedModuleSpecifier(statement: astns.Statement, ast: typeof astns): astns.StringLiteral | undefined {
  if (ast.isImportDeclaration(statement) && ast.isStringLiteral(statement.moduleSpecifier)) {
    return statement.moduleSpecifier;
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

export function registryFrameworkOf(specifier: string): (typeof REACHABILITY_FRAMEWORK_PACKAGES)[number] | undefined {
  return REACHABILITY_FRAMEWORK_PACKAGES.find(
    (framework) => specifier === framework.packageName || specifier.startsWith(`${framework.packageName}/`),
  );
}

/** Whether the import's module resolves to declarations, and each export the registry recognises the package through
 * resolves to a declaration of its own. */
export function frameworkTypesResolved(
  specifier: astns.StringLiteral,
  framework: (typeof REACHABILITY_FRAMEWORK_PACKAGES)[number],
  project: Project,
  compiler: AstCompiler,
): boolean {
  const moduleSymbol = project.checker.getSymbolAtLocation(specifier);
  if (!moduleSymbol || (moduleSymbol.declarations?.length ?? 0) === 0) return false;
  if (framework.requiredExports.length === 0) return true;
  const exports = project.checker.getExportsOfModule(moduleSymbol);
  return framework.requiredExports.every((name) => {
    const exported = exports.find((symbol) => symbol.name === name);
    if (!exported) return false;
    const resolved = (exported.flags & compiler.symbolFlags.Alias) !== 0 ? project.checker.getAliasedSymbol(exported) : exported;
    return (resolved.declarations?.length ?? 0) > 0;
  });
}
