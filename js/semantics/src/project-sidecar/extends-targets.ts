import { parseJsonc } from "./jsonc.js";
import { joinSegments } from "./reference-resolve.js";

/** The configs a config extends that the request holds, in the order they are written (a string, or an array of bases). */
export function extendsTargets(config: string, contentByPath: ReadonlyMap<string, string>): string[] {
  const content = contentByPath.get(config);
  if (content === undefined) return [];
  const declared = parseJsonc(Buffer.from(content, "base64").toString("utf8"))?.extends;
  const specifiers = typeof declared === "string" ? [declared] : Array.isArray(declared) ? declared : [];
  return specifiers.flatMap((specifier: unknown) => {
    const target = typeof specifier === "string" ? resolveExtends(config, specifier, contentByPath) : undefined;
    return target !== undefined && contentByPath.has(target) ? [target] : [];
  });
}

/**
 * A relative `extends` names a file beside the config, with `.json` added when it is left off; a package name or an
 * absolute path names none we hold. The two directories the compiler reads are "." and "..", the config's own directory
 * and its parent, so a config can extend itself or loop through its parent that way (#1154). Nothing else resolves: "./",
 * "./.", "../.." and a name written with a directory in it do not.
 */
function resolveExtends(fromConfig: string, specifier: string, contentByPath: ReadonlyMap<string, string>): string | undefined {
  const written = specifier.replace(/\\/g, "/");
  const directory = fromConfig.split("/").slice(0, -1);
  if (written === ".") return configOfDirectory(directory, contentByPath);
  if (written === "..") return directory.length === 0 ? undefined : configOfDirectory(directory.slice(0, -1), contentByPath);
  if (!written.startsWith("./") && !written.startsWith("../")) return undefined;
  const joined = joinSegments(directory, written.split("/"));
  if (joined === undefined) return undefined;
  return /\.json$/i.test(joined) ? joined : `${joined}.json`;
}

/**
 * The config the compiler reads for a directory: the file its package.json "tsconfig" field names, and the directory's
 * tsconfig.json when the field is absent, is not a string, or names nothing the request holds. tsc reads the field as an
 * extends path, which it verifies with --showConfig (#1154): a name ending in ".json" is that file and then that name with
 * ".json" added, any other name is that name with ".json" added, and when no such file is there it is a directory that
 * reads its tsconfig.json; a name that ends in a slash, or that is the repository root, is only the directory. A parent directory is allowed, and the file is read as JSON, not JSONC: comments
 * in the package.json make tsc ignore the field. An extensionless file and an upper-case ".JSON" are not followed.
 */
function configOfDirectory(directory: string[], contentByPath: ReadonlyMap<string, string>): string {
  const named = fieldTarget(directory, contentByPath);
  return named ?? [...directory, "tsconfig.json"].join("/");
}

function fieldTarget(directory: string[], contentByPath: ReadonlyMap<string, string>): string | undefined {
  const manifest = contentByPath.get([...directory, "package.json"].join("/"));
  if (manifest === undefined) return undefined;
  const field = strictJson(Buffer.from(manifest, "base64").toString("utf8"))?.tsconfig;
  if (typeof field !== "string" || field === "" || field.startsWith("/")) return undefined;
  const written = field.replace(/\\/g, "/");
  const joined = joinSegments(directory, written.split("/"));
  if (joined === undefined) return undefined;
  return fieldCandidates(written, joined).find((candidate) => contentByPath.has(candidate));
}

function fieldCandidates(written: string, joined: string): string[] {
  const asDirectory = joined === "" ? "tsconfig.json" : `${joined}/tsconfig.json`;
  if (written.endsWith("/") || joined === "") return [asDirectory];
  return joined.endsWith(".json") ? [joined, `${joined}.json`, asDirectory] : [`${joined}.json`, asDirectory];
}

function strictJson(text: string): Record<string, unknown> | undefined {
  try {
    const parsed: unknown = JSON.parse(text);
    return typeof parsed === "object" && parsed !== null ? (parsed as Record<string, unknown>) : undefined;
  } catch {
    return undefined;
  }
}
