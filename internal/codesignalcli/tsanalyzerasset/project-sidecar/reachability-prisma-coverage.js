import { moduleBindingOf } from "./reachability-module-binding.js";
import { isHeldClass, isNamespaceUseSearchable } from "./reachability-prisma-client-use.js";
import { PRISMA_CLIENT_CLASS, PRISMA_PACKAGE } from "./reachability-prisma-origin.js";
/**
 * Whether recognising a file's Prisma clients by where they come from leaves none of their calls unsearched. Every client the
 * file takes from @prisma/client has to be made by `new PrismaClient()` and held by a const (see isHeldClient). A client type a
 * class is handed, a client a function returns or extends, a default import, and a re-export of the package are not that: a
 * call through them is on a value the search cannot trace. Names the file takes from the package for anything else (the Prisma
 * namespace, an enum, a model type) make no client.
 */
export function prismaCallsAreSearchable(sf, context) {
    const { ast } = context.compiler;
    let searchable = true;
    const visit = (node) => {
        if (!searchable)
            return;
        const binding = bindingFromPackage(node, context);
        if (ast.isExportDeclaration(node) && isFromPackage(node.moduleSpecifier, ast))
            searchable = false;
        else if (binding !== undefined)
            searchable = bindingIsSearchable(node, binding, context);
        node.forEachChild(visit);
    };
    visit(sf);
    return searchable;
}
function isFromPackage(specifier, ast) {
    return specifier !== undefined && ast.isStringLiteral(specifier) && specifier.text === PRISMA_PACKAGE;
}
/** What a declaration binds from the package, type-only imports included, or undefined for any other declaration. A destructuring
 * `require` is read through its elements. */
function bindingFromPackage(declaration, context) {
    const { ast } = context.compiler;
    if (ast.isVariableDeclaration(declaration) && !ast.isIdentifier(declaration.name))
        return undefined;
    const binding = moduleBindingOf(declaration, ast, true);
    return binding !== undefined && binding !== "local" && !binding.reexport && binding.module.text === PRISMA_PACKAGE ? binding : undefined;
}
function bindingIsSearchable(declaration, binding, context) {
    if (binding.exported === "default")
        return false;
    const wholeModule = binding.exported === "*" || binding.exported === "=";
    if (binding.exported !== PRISMA_CLIENT_CLASS && !wholeModule)
        return true;
    const name = bindingName(declaration, context.compiler.ast);
    if (name === undefined)
        return false;
    return referencesOf(name, context).every((reference) => (wholeModule ? isNamespaceUseSearchable(reference, context) : isHeldClass(reference, context)));
}
function bindingName(declaration, ast) {
    const named = ast.isVariableDeclaration(declaration) || ast.isBindingElement(declaration) || ast.isImportSpecifier(declaration) || ast.isNamespaceImport(declaration) || ast.isImportEqualsDeclaration(declaration) || ast.isImportClause(declaration);
    const name = named ? declaration.name : undefined;
    return name !== undefined && ast.isIdentifier(name) ? name : undefined;
}
/** Every identifier in the declaration's file that names the same binding, other than the declaration itself. */
function referencesOf(name, context) {
    const { project, compiler } = context;
    const symbol = project.checker.getSymbolAtLocation(name);
    const found = [];
    const visit = (node) => {
        if (compiler.ast.isIdentifier(node) && node !== name && symbol !== undefined && project.checker.getSymbolAtLocation(node)?.id === symbol.id)
            found.push(node);
        node.forEachChild(visit);
    };
    visit(name.getSourceFile());
    return found;
}
//# sourceMappingURL=reachability-prisma-coverage.js.map