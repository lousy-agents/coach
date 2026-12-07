import { isDynamicImport } from "./reachability-dynamic.js";
import { GAP_DYNAMIC_IMPORT, GAP_UNESTABLISHED_IMPORT } from "./reachability-registry.js";
import { staticImportOf } from "./reachability-static-imports.js";
export const DYNAMIC_IMPORT_IN_SEARCHED_CODE = "a dynamic import() in the code searched for a route handler loads a module the search does not follow, so that handler's search is incomplete";
export const unestablishedImportMessage = (specifier, file) => `a static import of "${specifier}" in ${file}, in the code searched for a route handler, resolves to no first-party file and names no built-in module or declared dependency, so route handlers reachable through that import were not searched and that handler's search is incomplete; repair or resolve the import, or include the file in the tsconfig`;
const BOTH_KINDS = { dynamicImports: true };
export const UNESTABLISHED_ONLY = { dynamicImports: false };
const searchedFilesByRun = new WeakMap();
/**
 * Records a gap at every import in the first-party code searched for a handler that the search does not follow: the file that
 * registers it, the file that declares it, and every first-party module those import statically, transitively. An import() is
 * the dynamic-import gap, where the imported value goes is not tracked, so one whose result reaches the handler through any
 * holder, cast or member is counted. A static value import that resolves to no file in the snapshot, and is neither a built-in
 * module nor a package a package.json on the importing file's directory chain declares, is the unestablished-import gap. It says
 * whether that code holds any such import, so each handler that reaches one is known not to be clean, however many share it.
 */
export function recordUnfollowedImportsInSearchedCode(files, project, snapshot, acc, compiler, kinds = BOTH_KINDS) {
    const cache = searchedFilesByRun.get(acc) ?? new Map();
    searchedFilesByRun.set(acc, cache);
    const visited = new Set();
    const pending = [...files];
    let found = false;
    for (let sf = pending.pop(); sf !== undefined; sf = pending.pop()) {
        if (visited.has(sf.path))
            continue;
        visited.add(sf.path);
        const searched = cache.get(sf.path) ?? readSearchedFile(sf, project, snapshot, compiler.ast);
        cache.set(sf.path, searched);
        const dynamicImports = kinds.dynamicImports ? searched.dynamicImports : [];
        for (const dynamicImport of dynamicImports)
            acc.recordGap(GAP_DYNAMIC_IMPORT, DYNAMIC_IMPORT_IN_SEARCHED_CODE, dynamicImport, sf, snapshot);
        for (const specifier of searched.unestablishedImports) {
            acc.recordGap(GAP_UNESTABLISHED_IMPORT, unestablishedImportMessage(specifier.text, snapshot.toRepoPath(sf.path) ?? sf.fileName), specifier, sf, snapshot);
        }
        found ||= dynamicImports.length > 0 || searched.unestablishedImports.length > 0;
        pending.push(...searched.imports);
    }
    return found;
}
function readSearchedFile(sf, project, snapshot, ast) {
    const searched = { dynamicImports: [], imports: [], unestablishedImports: [] };
    const visit = (node) => {
        if (isDynamicImport(node, ast))
            searched.dynamicImports.push(node);
        const imported = staticImportOf(node, sf, project, snapshot, ast);
        if (imported.file)
            searched.imports.push(imported.file);
        if (imported.unestablished)
            searched.unestablishedImports.push(imported.unestablished);
        node.forEachChild(visit);
    };
    visit(sf);
    return searched;
}
//# sourceMappingURL=reachability-searched-imports.js.map