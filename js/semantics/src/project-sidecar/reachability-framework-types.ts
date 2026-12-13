import type * as astns from "typescript/unstable/ast";
import type { Project } from "typescript/unstable/sync";

import type { ReachabilityAccumulator } from "./reachability-accumulator.js";
import { isDependencySpecifier } from "./reachability-dependency.js";
import { expressRoutesAreSearchable } from "./reachability-express-coverage.js";
import { prismaCallsAreSearchable } from "./reachability-prisma-coverage.js";
import { PRISMA_PACKAGE } from "./reachability-prisma-origin.js";
import { importedModuleSpecifier } from "./reachability-import-specifiers.js";
import type { OriginContext } from "./reachability-origin.js";
import { mayBindRequiredExport } from "./reachability-required-export-bindings.js";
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
    if (recognisedByOrigin(sf, specifier, framework, { project, snapshot, compiler })) continue;
    acc.recordPackageGap(
      FRAMEWORK_TYPES_UNAVAILABLE,
      `types for ${framework.packageName} were not available to the scan (imported by ${snapshot.toRepoPath(sf.path) ?? sf.fileName}); ${framework.unsearched}`,
      framework.packageName,
      sf,
      snapshot,
    );
  }
}

/**
 * Whether the framework's types being unavailable leaves nothing unsearched in this file, because the search recognises what the
 * file binds from the package by where it comes from instead. Only an import of express itself, or of @prisma/client itself,
 * that a package.json declares is recognised that way, and only where everything the file does with it can be traced (see
 * expressRoutesAreSearchable and prismaCallsAreSearchable).
 */
function recognisedByOrigin(sf: astns.SourceFile, specifier: astns.StringLiteral, framework: (typeof REACHABILITY_FRAMEWORK_PACKAGES)[number], context: OriginContext): boolean {
  if (specifier.text !== framework.packageName || !isDependencySpecifier(specifier.text, sf.path, context.snapshot)) return false;
  if (framework.packageName === "express") return expressRoutesAreSearchable(sf, context);
  return framework.packageName === PRISMA_PACKAGE && prismaCallsAreSearchable(sf, context);
}

export function registryFrameworkOf(specifier: string): (typeof REACHABILITY_FRAMEWORK_PACKAGES)[number] | undefined {
  return REACHABILITY_FRAMEWORK_PACKAGES.find(
    (framework) => specifier === framework.packageName || specifier.startsWith(`${framework.packageName}/`),
  );
}

/** Whether the import's module resolves to declarations, and, for an import of the package itself or of a subpath that may
 * bind one of the exports the registry recognises the package through (@prisma/client/edge binding PrismaClient), each of
 * those exports resolves to a declaration of its own. A subpath imported only for other names, such as a type from
 * @prisma/client/runtime/library, does not carry those exports, so only its resolving is asked. */
export function frameworkTypesResolved(
  specifier: astns.StringLiteral,
  framework: (typeof REACHABILITY_FRAMEWORK_PACKAGES)[number],
  project: Project,
  compiler: AstCompiler,
): boolean {
  const moduleSymbol = project.checker.getSymbolAtLocation(specifier);
  if (!moduleSymbol || (moduleSymbol.declarations?.length ?? 0) === 0) return false;
  if (framework.requiredExports.length === 0) return true;
  if (specifier.text !== framework.packageName && !mayBindRequiredExport(specifier, framework.requiredExports, compiler.ast)) return true;
  const exports = project.checker.getExportsOfModule(moduleSymbol);
  return framework.requiredExports.every((name) => {
    const exported = exports.find((symbol) => symbol.name === name);
    if (!exported) return false;
    const resolved = (exported.flags & compiler.symbolFlags.Alias) !== 0 ? project.checker.getAliasedSymbol(exported) : exported;
    return (resolved.declarations?.length ?? 0) > 0;
  });
}
