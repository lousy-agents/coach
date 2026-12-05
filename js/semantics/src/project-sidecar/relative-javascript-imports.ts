import type * as astns from "typescript/unstable/ast";
import type { Project } from "typescript/unstable/sync";

import { isRelativeSpecifier, normalizeVirtualPath } from "./resolve.js";
import { emittedToSourceExtension, isTypeScriptSourcePath } from "./source-extensions.js";
import { isTypeOnlyExportDeclaration, isTypeOnlyImportClause } from "./type-only.js";
import { fromVirtualPath, toVirtualPath, type ProjectSnapshot } from "./vfs.js";

const JAVASCRIPT_EXTENSIONS = [".js", ".jsx", ".mjs", ".cjs"];
const EMITTED_EXTENSION = /\.(js|jsx|mjs|cjs)$/;

/**
 * The first-party JavaScript files a relative import in an analysed file reaches, whatever the tsconfig says (#1180(b)).
 * A relative path is resolved as a bundler or Node resolves it, by extension and index probing alone, against the
 * JavaScript the request names as being on disk under the roots: no baseUrl, no paths, no package exports, and nothing
 * under node_modules. A TypeScript source the same specifier reaches wins, so ./foo.js that is foo.ts is not JavaScript,
 * and a declaration file beside the JavaScript does not hide it. A type-only import is not an import of the file.
 */
export function relativeJavaScriptImports(
  projects: readonly Project[],
  snapshot: ProjectSnapshot,
  visited: ReadonlySet<string>,
  javaScriptOnDisk: readonly string[],
  ast: typeof astns,
): string[] {
  const onDisk = new Set(javaScriptOnDisk.filter((path) => !isUnderNodeModules(path)).map(toVirtualPath));
  if (onDisk.size === 0) return [];
  const typeScript = typeScriptSources(snapshot);
  const reached = new Set<string>();
  for (const { sourceFile, virtualPath } of analysedSourceFiles(projects, snapshot, visited)) {
    const directory = virtualPath.slice(0, virtualPath.lastIndexOf("/"));
    for (const specifier of relativeSpecifiers(sourceFile, ast)) {
      const hit = javaScriptReachedBy(directory, specifier, typeScript, onDisk);
      const repoPath = hit === undefined ? undefined : fromVirtualPath(hit);
      if (repoPath !== undefined) reached.add(repoPath);
    }
  }
  return [...reached].sort();
}

function isUnderNodeModules(path: string): boolean {
  return path.split("/").includes("node_modules");
}

function typeScriptSources(snapshot: ProjectSnapshot): ReadonlySet<string> {
  return new Set([...snapshot.nonMirrorVirtualPaths].filter((path) => isTypeScriptSourcePath(path) && !path.endsWith(".d.ts")));
}

function* analysedSourceFiles(
  projects: readonly Project[],
  snapshot: ProjectSnapshot,
  visited: ReadonlySet<string>,
): Generator<{ sourceFile: astns.SourceFile; virtualPath: string }> {
  const done = new Set<string>();
  for (const project of projects) {
    for (const rootFile of project.rootFiles) {
      const canonical = snapshot.canonicalizeVirtualPath(rootFile);
      if (!visited.has(canonical) || done.has(canonical)) continue;
      const sourceFile = project.program.getSourceFile(rootFile) ?? project.program.getSourceFile(canonical);
      if (sourceFile === undefined) continue;
      done.add(canonical);
      yield { sourceFile, virtualPath: canonical };
    }
  }
}

function javaScriptReachedBy(
  directory: string,
  specifier: string,
  typeScript: ReadonlySet<string>,
  onDisk: ReadonlySet<string>,
): string | undefined {
  const base = normalizeVirtualPath(`${directory}/${specifier}`);
  if (EMITTED_EXTENSION.test(base)) {
    const sourceForms = [emittedToSourceExtension(base), base.replace(EMITTED_EXTENSION, ".tsx")];
    return sourceForms.some((form) => typeScript.has(form)) || !onDisk.has(base) ? undefined : base;
  }
  for (const stem of [base, `${base}/index`]) {
    const hit = probeStem(stem, typeScript, onDisk);
    if (hit !== undefined) return hit === TYPESCRIPT_WINS ? undefined : hit;
  }
  return undefined;
}

const TYPESCRIPT_WINS = "typescript";

/**
 * What an extensionless stem names: TypeScript, which is tried first and ends the search with no JavaScript file as a
 * bundler's own extension order does, a JavaScript path, or nothing, so the next stem is tried. A path always starts with
 * a slash, so TYPESCRIPT_WINS cannot be one.
 */
function probeStem(stem: string, typeScript: ReadonlySet<string>, onDisk: ReadonlySet<string>): string | undefined {
  if (typeScript.has(`${stem}.ts`) || typeScript.has(`${stem}.tsx`)) return TYPESCRIPT_WINS;
  return JAVASCRIPT_EXTENSIONS.map((extension) => `${stem}${extension}`).find((path) => onDisk.has(path));
}

function relativeSpecifiers(sourceFile: astns.SourceFile, ast: typeof astns): string[] {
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
