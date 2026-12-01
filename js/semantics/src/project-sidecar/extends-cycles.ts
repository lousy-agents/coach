import { extendsTargets } from "./extends-targets.js";
import type { Diagnostic } from "./protocol.js";

/** The configs a scan must not open because their `extends` chain loops, and one diagnostic naming each loop (#1096). */
export interface ExtendsCycles {
  blocked: ReadonlySet<string>;
  diagnostics: Diagnostic[];
}

/**
 * Walks every config's `extends` chain through the configs the request holds. A chain that revisits a config is a cycle
 * that the compiler never finishes reading, so each config on it, each config whose chain reaches it, and each config
 * that references one of those, is blocked rather than opened. A base reached by two paths is not a cycle. A base the
 * request does not hold (an npm package, a file the scan was not sent) ends its chain, as the compiler treats it.
 */
export function findExtendsCycles(
  configs: readonly string[],
  contentByPath: ReadonlyMap<string, string>,
  references: ReadonlyMap<string, readonly string[]>,
): ExtendsCycles {
  const walk = new CycleWalk((config) => extendsTargets(config, contentByPath));
  for (const config of [...configs].sort()) walk.visit(config);
  return { blocked: withReferrers(walk.blocked, references), diagnostics: walk.diagnostics };
}

class CycleWalk {
  readonly blocked = new Set<string>();
  readonly diagnostics: Diagnostic[] = [];
  private readonly done = new Set<string>();
  private readonly stack: string[] = [];

  constructor(private readonly basesOf: (config: string) => string[]) {}

  visit(config: string): void {
    if (this.done.has(config)) return;
    this.stack.push(config);
    for (const target of this.basesOf(config)) this.follow(config, target);
    this.stack.pop();
    this.done.add(config);
  }

  private follow(config: string, target: string): void {
    const at = this.stack.indexOf(target);
    if (at === -1) this.visit(target);
    else this.close(at, target);
    if (this.blocked.has(target)) this.blocked.add(config);
  }

  private close(at: number, target: string): void {
    const members = this.stack.slice(at);
    for (const member of members) this.blocked.add(member);
    this.diagnostics.push(cycleDiagnostic([...members, target]));
  }
}

/** The compiler loads the projects a config references when it opens the config, so a config that references a blocked one would stall it too. */
function withReferrers(blocked: ReadonlySet<string>, references: ReadonlyMap<string, readonly string[]>): ReadonlySet<string> {
  const all = new Set(blocked);
  let changed = true;
  while (changed) {
    const before = all.size;
    for (const [config, targets] of references) if (targets.some((target) => all.has(target))) all.add(config);
    changed = all.size > before;
  }
  return all;
}

function cycleDiagnostic(loop: readonly string[]): Diagnostic {
  return {
    code: "ts_extends_cycle",
    path: loop[0],
    message: `tsconfig extends cycle: ${loop.join(" -> ")}; the configs on the cycle, and those that extend or reference one of them, are not opened`,
  };
}
