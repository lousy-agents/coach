import { posix } from "node:path";

import type { BaseUrl } from "./base-url.js";
import { RESOLUTION_EXTERNAL, RESOLUTION_UNRESOLVED, type Diagnostic, type ImportEdgeFact } from "./protocol.js";
import { isBareSpecifier, isDependencySpecifier } from "./reachability-dependency.js";
import { toVirtualPath, type ProjectSnapshot } from "./vfs.js";

function cause(config: string, message: string): Diagnostic {
  return { code: "ts_base_url_unresolved_import", path: config, message };
}

/**
 * The extensions an import can end in and still name data rather than code, so a miss hides no edge a layer rule
 * reads. A module extension (.ts, .js and their variants, or none at all) is never one of them.
 */
const ASSET_EXTENSIONS: ReadonlySet<string> = new Set(
  "css scss sass less styl svg png jpg jpeg gif webp avif ico bmp woff woff2 ttf eot mp3 mp4 webm wav html md txt graphql gql yaml yml json"
    .split(" ")
    .map((extension) => `.${extension}`),
);

export interface JudgedEdges {
  edges: ImportEdgeFact[];
  diagnostics: Diagnostic[];
}

/**
 * Settles the bare specifiers of a `baseUrl` project's edges that resolved to no file. A declared dependency is a
 * package, as TypeScript 5 reads it after `baseUrl`. A specifier whose first segment names something under `baseUrl`,
 * or one an alias claimed, is first-party code Coach could not follow, and is reported with one cause per config.
 */
export function judgeBaseUrlEdges(
  edges: readonly ImportEdgeFact[],
  declared: BaseUrl,
  snapshot: ProjectSnapshot,
  repositoryPaths: readonly string[],
): JudgedEdges {
  const { config, directory } = declared;
  if (directory === undefined) {
    return {
      edges: [...edges],
      diagnostics: [
        cause(
          config,
          `${config} declares a "baseUrl" that coach cannot apply (it names a directory outside the repository, or the config could not be rewritten), so imports through it were not followed; replace "baseUrl" with "paths" entries that point inside the repository`,
        ),
      ],
    };
  }
  const unfollowed: ImportEdgeFact[] = [];
  const judged = edges.map((edge) => {
    if (edge.resolution !== RESOLUTION_UNRESOLVED && edge.resolution !== RESOLUTION_EXTERNAL) return edge;
    const specifier = edge.to.slice(edge.to.indexOf(":") + 1);
    const from = toVirtualPath(edge.from.slice("file:".length));
    if (!isBareSpecifier(specifier)) return edge;
    if (isDependencySpecifier(specifier, from, snapshot)) return { ...edge, to: `external:${specifier}`, resolution: RESOLUTION_EXTERNAL };
    if (edge.resolution === RESOLUTION_EXTERNAL && !isHeldUnder(directory, specifier, repositoryPaths)) return edge;
    if (ASSET_EXTENSIONS.has(posix.extname(specifier.split("?")[0]).toLowerCase())) return edge;
    const missed = { ...edge, to: `unresolved:${specifier}`, resolution: RESOLUTION_UNRESOLVED };
    unfollowed.push(missed);
    return missed;
  });
  return { edges: judged, diagnostics: unfollowedCause(config, unfollowed) };
}

/** The endings an import can leave off a file it names. */
const OMITTED_EXTENSIONS = ["ts", "tsx", "d.ts", "mts", "cts", "js", "jsx", "mjs", "cjs", "vue"];

/** Whether the specifier's first segment is a directory, or a source file, directly under the directory. */
function isHeldUnder(directory: string, specifier: string, repositoryPaths: readonly string[]): boolean {
  const named = `${directory}/${specifier.split("/")[0]}`;
  return repositoryPaths.some((path) => {
    const virtual = toVirtualPath(path);
    return virtual === named || virtual.startsWith(`${named}/`) || OMITTED_EXTENSIONS.some((extension) => virtual === `${named}.${extension}`);
  });
}

function unfollowedCause(config: string, unfollowed: readonly ImportEdgeFact[]): Diagnostic[] {
  const first = unfollowed[0];
  if (first === undefined) return [];
  const more = unfollowed.length > 1 ? `, and ${unfollowed.length - 1} more like it` : "";
  return [
    cause(
      config,
      `${config} declares "baseUrl", and "${first.to.slice("unresolved:".length)}" at ${first.site}${more} resolves to no source file coach read, so layer rules cannot check it. Coach does not read a .vue file, or a file left out of git, and no change is needed for a correct import of one; repair an import that is broken, or write its alias under "paths" with a target that exists`,
    ),
  ];
}
