import { constants } from "node:fs";
import { open } from "node:fs/promises";
import { describeErrorWithoutPaths } from "./describe-error.js";
import { CompilerLoadError } from "./compiler-load-error.js";
import { requireInsidePackage, resolveExportURL } from "./compiler-exports.js";
import { requirePackageImports } from "./compiler-imports.js";
import { adapterFor } from "./compiler-adapter.js";
export { CompilerLoadError };
/**
 * Every `ast.<name>` this sidecar calls, so version skew that drops one
 * surfaces as a CompilerLoadError rather than a mid-analysis TypeError.
 * Keep in sync with `grep -rn "ast\.\w\+" src/project-sidecar/*.ts`.
 */
const AST_REQUIRED_EXPORTS = [
    "isArrowFunction",
    "isCallExpression",
    "isClassDeclaration",
    "isClassExpression",
    "isExportDeclaration",
    "isFunctionDeclaration",
    "isFunctionExpression",
    "isIdentifier",
    "isImportClause",
    "isImportDeclaration",
    "isImportSpecifier",
    "isMethodDeclaration",
    "isNamedExports",
    "isNamedImports",
    "isPropertyAccessExpression",
    "isSourceFile",
    "isStringLiteral",
    "isVariableDeclaration",
    "SyntaxKind",
];
/**
 * Dynamically loads the three API subpaths this
 * sidecar needs directly from `rootURL`'s own package.json `exports` map,
 * rather than via bare-specifier resolution (which Node would always
 * satisfy from this package's own node_modules, regardless of rootURL).
 * A subpath missing from `exports`, or a resolved module missing a
 * required named export, is reported as a CompilerLoadError -- a
 * qualified incomplete report the caller turns into a structured Response
 * error, not a crash.
 */
export async function loadCompiler(rootURL) {
    const pkg = await readCompilerPackageJson(rootURL);
    requirePackageImports(pkg);
    const adapter = adapterFor(pkg);
    const { subpaths } = adapter;
    const syncURL = resolveExportURL(pkg, rootURL, subpaths.sync);
    const astURL = resolveExportURL(pkg, rootURL, subpaths.ast);
    const fsURL = resolveExportURL(pkg, rootURL, subpaths.fs);
    await requireInsidePackage(rootURL, [syncURL, astURL, fsURL]);
    const [sync, ast, fsMod] = await Promise.all([
        importCompilerModule(syncURL, subpathName(subpaths.sync)),
        importCompilerModule(astURL, subpathName(subpaths.ast)),
        importCompilerModule(fsURL, subpathName(subpaths.fs)),
    ]);
    for (const name of AST_REQUIRED_EXPORTS)
        requireExport(ast, name);
    return {
        ...adapter.bind(requireExport(sync, "API"), requireExport(fsMod, adapter.fileSystemExport)),
        symbolFlags: requireExport(sync, "SymbolFlags"),
        signatureKind: requireExport(sync, "SignatureKind"),
        typeFlags: requireExport(sync, "TypeFlags"),
        ast: ast,
    };
}
function subpathName(subpath) {
    return `typescript${subpath.slice(1)}`;
}
async function readCompilerPackageJson(rootURL) {
    const pkgURL = new URL("package.json", rootURL);
    let raw;
    try {
        raw = await readBoundedRegularFile(pkgURL);
    }
    catch (err) {
        throw new CompilerLoadError(`could not read the resolved TypeScript compiler's package.json: ${describeErrorWithoutPaths(err)}`);
    }
    try {
        return JSON.parse(raw);
    }
    catch (err) {
        throw new CompilerLoadError(`could not parse the resolved TypeScript compiler's package.json: ${describeErrorWithoutPaths(err)}`);
    }
}
/** The most a compiler's package.json may be: far past any real one, and the cap the Go side reads it with. */
const MAX_COMPILER_PACKAGE_JSON_BYTES = 1 << 20;
/**
 * Reads a file the way a path in a checkout has to be read: opened without blocking, so a FIFO is refused rather than
 * waited on, and only when the open handle says it is a regular file of a bounded size, so a device that never ends is
 * never read.
 */
async function readBoundedRegularFile(url) {
    const handle = await open(url, constants.O_RDONLY | constants.O_NONBLOCK);
    try {
        const info = await handle.stat();
        if (!info.isFile())
            throw new Error("not a regular file");
        if (info.size > MAX_COMPILER_PACKAGE_JSON_BYTES)
            throw new Error("larger than the limit");
        return await handle.readFile("utf8");
    }
    finally {
        await handle.close();
    }
}
async function importCompilerModule(url, subpath) {
    try {
        return (await import(url.href));
    }
    catch (err) {
        throw new CompilerLoadError(`failed to load ${subpath} from the resolved TypeScript compiler: ${describeErrorWithoutPaths(err)}`);
    }
}
function requireExport(mod, name) {
    const value = mod[name];
    if (value === undefined) {
        throw new CompilerLoadError(`resolved TypeScript compiler module does not export required API "${name}"`);
    }
    return value;
}
//# sourceMappingURL=compiler-load.js.map