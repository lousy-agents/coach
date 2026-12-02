import { extendsTargets } from "./extends-targets.js";
/**
 * Walks every config's `extends` chain through the configs the request holds. A chain that revisits a config is a cycle
 * that the compiler never finishes reading, so each config on it, each config whose chain reaches it, and each config
 * that references one of those, is blocked rather than opened. A base reached by two paths is not a cycle. A base the
 * request does not hold (an npm package, a file the scan was not sent) ends its chain, as the compiler treats it.
 */
export function findExtendsCycles(configs, contentByPath, references) {
    const walk = new CycleWalk((config) => extendsTargets(config, contentByPath));
    for (const config of [...configs].sort())
        walk.visit(config);
    return { blocked: withReferrers(walk.blocked, references), diagnostics: walk.diagnostics };
}
class CycleWalk {
    basesOf;
    blocked = new Set();
    diagnostics = [];
    done = new Set();
    stack = [];
    constructor(basesOf) {
        this.basesOf = basesOf;
    }
    visit(config) {
        if (this.done.has(config))
            return;
        this.stack.push(config);
        for (const target of this.basesOf(config))
            this.follow(config, target);
        this.stack.pop();
        this.done.add(config);
    }
    follow(config, target) {
        const at = this.stack.indexOf(target);
        if (at === -1)
            this.visit(target);
        else
            this.close(at, target);
        if (this.blocked.has(target))
            this.blocked.add(config);
    }
    close(at, target) {
        const members = this.stack.slice(at);
        for (const member of members)
            this.blocked.add(member);
        this.diagnostics.push(cycleDiagnostic([...members, target]));
    }
}
/** The compiler loads the projects a config references when it opens the config, so a config that references a blocked one would stall it too. */
function withReferrers(blocked, references) {
    const all = new Set(blocked);
    let changed = true;
    while (changed) {
        const before = all.size;
        for (const [config, targets] of references)
            if (targets.some((target) => all.has(target)))
                all.add(config);
        changed = all.size > before;
    }
    return all;
}
function cycleDiagnostic(loop) {
    return {
        code: "ts_extends_cycle",
        path: loop[0],
        message: `tsconfig extends cycle: ${loop.join(" -> ")}; the configs on the cycle, and those that extend or reference one of them, are not opened`,
    };
}
//# sourceMappingURL=extends-cycles.js.map