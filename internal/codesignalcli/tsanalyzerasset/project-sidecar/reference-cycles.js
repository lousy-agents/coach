/** One diagnostic for each config that references a config on the path that leads to it, in sorted order. */
export function cycleDiagnostics(graph) {
    const diagnostics = [];
    const done = new Set();
    const onPath = new Set();
    const visit = (config) => {
        onPath.add(config);
        for (const target of graph.get(config) ?? []) {
            if (onPath.has(target)) {
                diagnostics.push({ code: "ts_reference_cycle", path: config, message: `${config} references ${target}, which references it back; each config is opened once` });
            }
            else if (!done.has(target)) {
                visit(target);
            }
        }
        onPath.delete(config);
        done.add(config);
    };
    for (const config of [...graph.keys()].sort())
        if (!done.has(config))
            visit(config);
    return diagnostics;
}
//# sourceMappingURL=reference-cycles.js.map