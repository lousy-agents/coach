import { parseJsonc } from "./jsonc.js";
import type { Diagnostic } from "./protocol.js";
import { joinSegments } from "./reference-resolve.js";

/** The configs a scan must not open because their `extends` chain loops, and one diagnostic naming each loop (#1096). */
export interface ExtendsCycles {
  blocked: ReadonlySet<string>;
  diagnostics: Diagnostic[];
}

/**
 * Walks every config's `extends` chain through the configs the request holds. A chain that revisits a config is a cycle
 * that the compiler never finishes reading, so each config on it, each config whose chain reaches it, and each config
 * that references one of those, is blocked rather than opened. A base reached by two paths is not a cycle. A base the request does not hold (an npm package, a
 * file the scan was not sent) ends its chain, as the compiler treats it.
 */
export function findExtendsCycles(
  configs: readonly string[],
  contentByPath: ReadonlyMap<string, string>,
  references: ReadonlyMap<string, readonly string[]>,
): ExtendsCycles {
  const bases = new Map<string, string[]>();
  const baseOf = (config: string): string[] => {
    let found = bases.get(config);
    if (found === undefined) {
      found = extendsTargets(config, contentByPath);
      bases.set(config, found);
    }
    return found;
  };

  const blocked = new Set<string>();
  const done = new Set<string>();
  const diagnostics: Diagnostic[] = [];
  const stack: string[] = [];

  const visit = (config: string): void => {
    stack.push(config);
    for (const target of baseOf(config)) {
      const at = stack.indexOf(target);
      if (at !== -1) {
        const loop = [...stack.slice(at), target];
        for (const member of stack.slice(at)) blocked.add(member);
        diagnostics.push(cycleDiagnostic(loop));
      } else if (!done.has(target)) {
        visit(target);
      }
      if (blocked.has(target)) blocked.add(config);
    }
    stack.pop();
    done.add(config);
  };

  for (const config of [...configs].sort()) if (!done.has(config)) visit(config);
  blockReferrers(blocked, references);
  return { blocked, diagnostics };
}

/** The compiler loads the projects a config references when it opens the config, so a config that references a blocked one would stall it too. */
function blockReferrers(blocked: Set<string>, references: ReadonlyMap<string, readonly string[]>): void {
  let changed = true;
  while (changed) {
    changed = false;
    for (const [config, targets] of references) {
      if (!blocked.has(config) && targets.some((target) => blocked.has(target))) {
        blocked.add(config);
        changed = true;
      }
    }
  }
}

function cycleDiagnostic(loop: readonly string[]): Diagnostic {
  return {
    code: "ts_extends_cycle",
    path: loop[0],
    message: `tsconfig extends cycle: ${loop.join(" -> ")}; the configs on the cycle, and those that extend or reference one of them, are not opened`,
  };
}

function extendsTargets(config: string, contentByPath: ReadonlyMap<string, string>): string[] {
  const content = contentByPath.get(config);
  if (content === undefined) return [];
  const declared = parseJsonc(Buffer.from(content, "base64").toString("utf8"))?.extends;
  const specifiers = typeof declared === "string" ? [declared] : Array.isArray(declared) ? declared : [];
  return specifiers.flatMap((specifier: unknown) => {
    const target = typeof specifier === "string" ? resolveExtends(config, specifier) : undefined;
    return target !== undefined && contentByPath.has(target) ? [target] : [];
  });
}

/** A relative `extends` names a file beside the config, with `.json` added when it is left off; a package name or an absolute path names none we hold. */
function resolveExtends(fromConfig: string, specifier: string): string | undefined {
  const written = specifier.replace(/\\/g, "/");
  if (!written.startsWith("./") && !written.startsWith("../")) return undefined;
  const joined = joinSegments(fromConfig.split("/").slice(0, -1), written.split("/"));
  if (joined === undefined) return undefined;
  return /\.json$/i.test(joined) ? joined : `${joined}.json`;
}
