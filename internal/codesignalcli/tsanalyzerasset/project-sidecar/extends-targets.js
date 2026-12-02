import { parseJsonc } from "./jsonc.js";
import { joinSegments } from "./reference-resolve.js";
/** The configs a config extends that the request holds, in the order they are written (a string, or an array of bases). */
export function extendsTargets(config, contentByPath) {
    const content = contentByPath.get(config);
    if (content === undefined)
        return [];
    const declared = parseJsonc(Buffer.from(content, "base64").toString("utf8"))?.extends;
    const specifiers = typeof declared === "string" ? [declared] : Array.isArray(declared) ? declared : [];
    return specifiers.flatMap((specifier) => {
        const target = typeof specifier === "string" ? resolveExtends(config, specifier) : undefined;
        return target !== undefined && contentByPath.has(target) ? [target] : [];
    });
}
/**
 * A relative `extends` names a file beside the config, with `.json` added when it is left off; a package name or an
 * absolute path names none we hold. The two directories the compiler reads are "." and "..", which it resolves to the
 * tsconfig.json of the config's own directory and of its parent, so a config can extend itself or loop through its
 * parent that way (#1154). Nothing else resolves: "./", "./.", "../.." and a name written with a directory in it do not.
 */
function resolveExtends(fromConfig, specifier) {
    const written = specifier.replace(/\\/g, "/");
    const directory = fromConfig.split("/").slice(0, -1);
    if (written === ".")
        return [...directory, "tsconfig.json"].join("/");
    if (written === "..")
        return directory.length === 0 ? undefined : [...directory.slice(0, -1), "tsconfig.json"].join("/");
    if (!written.startsWith("./") && !written.startsWith("../"))
        return undefined;
    const joined = joinSegments(directory, written.split("/"));
    if (joined === undefined)
        return undefined;
    return /\.json$/i.test(joined) ? joined : `${joined}.json`;
}
//# sourceMappingURL=extends-targets.js.map