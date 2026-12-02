import { constants } from "node:fs";
import { open, realpath } from "node:fs/promises";
import { sep } from "node:path";
import { fileURLToPath } from "node:url";
import { describeErrorWithoutPaths } from "./describe-error.js";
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
/** Thrown for a compiler module that failed to resolve/load/declare the
 * required unstable API surface, or for a missing/invalid --native-package
 * argument. Distinct from SidecarBackendError, which covers a loaded
 * compiler whose native backend then fails to spawn. */
export class CompilerLoadError extends Error {
}
/**
 * Dynamically loads the three `typescript/unstable/*` subpaths this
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
    const syncURL = resolveExportURL(pkg, rootURL, "./unstable/sync");
    const astURL = resolveExportURL(pkg, rootURL, "./unstable/ast");
    const fsURL = resolveExportURL(pkg, rootURL, "./unstable/fs");
    await requireInsidePackage(rootURL, [syncURL, astURL, fsURL]);
    const [sync, ast, fsMod] = await Promise.all([
        importCompilerModule(syncURL, "typescript/unstable/sync"),
        importCompilerModule(astURL, "typescript/unstable/ast"),
        importCompilerModule(fsURL, "typescript/unstable/fs"),
    ]);
    for (const name of AST_REQUIRED_EXPORTS)
        requireExport(ast, name);
    return {
        api: requireExport(sync, "API"),
        symbolFlags: requireExport(sync, "SymbolFlags"),
        ast: ast,
        createVirtualFileSystem: requireExport(fsMod, "createVirtualFileSystem"),
    };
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
function resolveExportURL(pkg, rootURL, subpath) {
    const exportsField = pkg.exports;
    const mapped = exportsField !== null && typeof exportsField === "object" ? exportsField[subpath] : undefined;
    const relative = typeof mapped === "string" ? mapped : pickConditionalExport(mapped);
    if (!relative) {
        throw new CompilerLoadError(`resolved TypeScript compiler does not declare a "${subpath}" export (required unstable API)`);
    }
    if (!isPackageTarget(relative)) {
        throw new CompilerLoadError(`the resolved TypeScript compiler's "${subpath}" export does not name a file inside its package`);
    }
    return new URL(relative, rootURL);
}
/**
 * Node's rule for the target of an exports entry: it starts with "./" and no segment after that is empty, ".", ".." or
 * "node_modules", so it can only name a file under the package. Anything else is read as a path out of it.
 */
function isPackageTarget(target) {
    if (!target.startsWith("./") || target.includes("%"))
        return false;
    return !target
        .slice(2)
        .split(/[\\/]/)
        .some((segment) => segment === "" || segment === "." || segment === ".." || segment.toLowerCase() === "node_modules");
}
/**
 * Every module this loads is a file whose real path, after every link, is under the real directory of the compiler package, so
 * a link inside the package cannot make an export name a file somewhere else.
 */
async function requireInsidePackage(rootURL, targets) {
    const root = await realpath(fileURLToPath(rootURL));
    for (const target of targets) {
        let real;
        try {
            real = await realpath(fileURLToPath(target));
        }
        catch (err) {
            throw new CompilerLoadError(`could not resolve a module of the resolved TypeScript compiler: ${describeErrorWithoutPaths(err)}`);
        }
        if (real !== root && !real.startsWith(root + sep)) {
            throw new CompilerLoadError("a module of the resolved TypeScript compiler is not a file inside its package");
        }
    }
}
function pickConditionalExport(mapped) {
    if (mapped === null || typeof mapped !== "object")
        return undefined;
    const record = mapped;
    for (const key of ["node", "import", "default"]) {
        const value = record[key];
        if (typeof value === "string")
            return value;
    }
    return undefined;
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