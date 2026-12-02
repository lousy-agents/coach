import type * as astns from "typescript/unstable/ast";
import type { Project } from "typescript/unstable/sync";
import type { ReachabilityAccumulator } from "./reachability-accumulator.js";
import { REACHABILITY_FRAMEWORK_PACKAGES } from "./reachability-registry.js";
import type { AstCompiler } from "./reachability-types.js";
import type { ProjectSnapshot } from "./vfs.js";
/**
 * Raises one FRAMEWORK_TYPES_UNAVAILABLE diagnostic per registry framework package that sf imports without its types
 * resolving. Route and sink recognition both read the checker's types, so without them the search sees no route and no
 * sink and would otherwise report nothing at all.
 */
export declare function recordUnavailableFrameworkTypes(sf: astns.SourceFile, project: Project, snapshot: ProjectSnapshot, acc: ReachabilityAccumulator, compiler: AstCompiler): void;
/** The module a top-level statement brings in: an import, an import-equals require, a re-export (`export … from`), or a
 * variable initialised with a CommonJS require. A barrel that re-exports a framework imports it as surely as a file that
 * uses it directly. */
export declare function importedModuleSpecifier(statement: astns.Statement, ast: typeof astns): astns.StringLiteral | undefined;
export declare function registryFrameworkOf(specifier: string): (typeof REACHABILITY_FRAMEWORK_PACKAGES)[number] | undefined;
/** Whether the import's module resolves to declarations, and each export the registry recognises the package through
 * resolves to a declaration of its own. */
export declare function frameworkTypesResolved(specifier: astns.StringLiteral, framework: (typeof REACHABILITY_FRAMEWORK_PACKAGES)[number], project: Project, compiler: AstCompiler): boolean;
//# sourceMappingURL=reachability-framework-types.d.ts.map