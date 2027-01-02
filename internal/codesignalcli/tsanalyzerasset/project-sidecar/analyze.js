import { migrateBaseUrl } from "./base-url.js";
import { busyWaitMs, ProjectScan } from "./analyze-ingest.js";
import { compilerLibDirectories, standardLibraryReader } from "./standard-library-reader.js";
import { computeRootScopes, countFilesListedByMultipleProjects } from "./analyze-roots.js";
import { relativeJavaScriptImports } from "./relative-javascript-imports.js";
import { SidecarBackendError, } from "./analyze-types.js";
import { canonicalizeDiagnostics, canonicalizeEdges } from "./canonical.js";
import { describeErrorWithoutPaths } from "./describe-error.js";
import { discoverProjectConfigs } from "./discover.js";
import { isTypeScriptSourcePath } from "./source-extensions.js";
import { SIDECAR_PHASE, } from "./protocol.js";
import { canonicalizeCallGraph, canonicalizeReachabilityFacts } from "./reachability.js";
import { noRouteSourcesDiagnostics } from "./reachability-no-route-sources.js";
import { buildProjectSnapshot, toVirtualPath } from "./vfs.js";
export { SidecarBackendError };
export function analyzeProject(opts) {
    const deadline = opts.timeoutMs && opts.timeoutMs > 0 ? Date.now() + opts.timeoutMs : undefined;
    const snapshot = buildProjectSnapshot(opts.files, opts.compiler.confineFileSystem, opts.listingPaths, standardLibraryReader(compilerLibDirectories(opts.tsserverPath)));
    const discovery = discoverProjectConfigs(opts.files, opts.roots);
    const tsconfigPaths = discovery.paths;
    const counts = { files_seen: opts.files.length, tsconfig_count: tsconfigPaths.length };
    if (tsconfigPaths.length === 0) {
        return discovery.diagnostics.length > 0
            ? emptyAnalysisResult({ phase: SIDECAR_PHASE, complete: false, counts, diagnostics: canonicalizeDiagnostics(discovery.diagnostics) }, opts.roots, snapshot, opts.files)
            : emptyComplete(counts, opts.files, opts.roots, snapshot);
    }
    if (deadline !== undefined && Date.now() >= deadline) {
        return timeoutBeforeStart(counts, opts.timeoutMs ?? 0, opts.roots, snapshot, opts.files);
    }
    const opening = openAnalysisProjects(snapshot, discovery, opts);
    try {
        return runProjects(opening, discovery, opts, deadline, counts);
    }
    finally {
        opening.session.close();
    }
}
/** Opens the discovered configs, and opens them again over migrated copies where any of them declares `baseUrl`. */
function openAnalysisProjects(snapshot, discovery, opts) {
    const open = (view) => {
        const session = startAnalysisSession(view, opts.compiler.startSession, opts.tsserverPath);
        try {
            return { session, snapshot: view, projects: session.openProjects(discovery.paths.map(toVirtualPath)), baseUrls: new Map() };
        }
        catch (err) {
            session.close();
            throw err;
        }
    };
    const first = open(snapshot);
    const migration = migrateBaseUrl(first.projects, opts.files, snapshot);
    if (migration.files === undefined)
        return { ...first, baseUrls: migration.declared };
    first.session.close();
    return { ...open(snapshotOf(opts, migration.files)), baseUrls: migration.declared };
}
function snapshotOf(opts, files) {
    return buildProjectSnapshot(files, opts.compiler.confineFileSystem, opts.listingPaths, standardLibraryReader(compilerLibDirectories(opts.tsserverPath)));
}
function emptyComplete(counts, files, roots, snapshot) {
    const hasTsSources = files.some((f) => isTypeScriptSourcePath(f.path));
    return hasTsSources
        ? sourcesWithNoProjectConfigResult(counts, roots, snapshot, files)
        : vacuousProjectResult(counts, roots, snapshot, files);
}
function emptyAnalysisResult(coverage, roots, snapshot, files) {
    return {
        edges: [],
        callGraph: [],
        reachabilityFacts: [],
        coverage,
        rootScopes: computeRootScopes(roots, [], snapshot, new Set(), files),
    };
}
function vacuousProjectResult(counts, roots, snapshot, files) {
    return emptyAnalysisResult({ phase: SIDECAR_PHASE, complete: true, counts }, roots, snapshot, files);
}
function sourcesWithNoProjectConfigResult(counts, roots, snapshot, files) {
    return emptyAnalysisResult({
        phase: SIDECAR_PHASE,
        complete: false,
        counts,
        diagnostics: [
            { code: "ts_no_project_config", message: "no tsconfig.json was discovered while .ts/.tsx sources were provided" },
        ],
    }, roots, snapshot, files);
}
function timeoutBeforeStart(counts, timeoutMs, roots, snapshot, files) {
    return emptyAnalysisResult({
        phase: SIDECAR_PHASE,
        complete: false,
        counts,
        budgets: { timeout_ms: timeoutMs },
        diagnostics: [{ code: "ts_sidecar_timeout", message: "timeout_ms exceeded before analysis started" }],
    }, roots, snapshot, files);
}
function startAnalysisSession(snapshot, startSession, tsserverPath) {
    try {
        return startSession(snapshot.fs, tsserverPath);
    }
    catch (err) {
        throw new SidecarBackendError(`failed to start ts sidecar analysis backend: ${describeErrorWithoutPaths(err)}`);
    }
}
function runProjects({ snapshot, projects: opened, baseUrls }, discovery, opts, deadline, counts) {
    // Sorted by config path, so a file that several projects list is read once, by the first of them.
    const projects = [...opened].sort((a, b) => (a.configFileName < b.configFileName ? -1 : a.configFileName > b.configFileName ? 1 : 0));
    const visited = new Set();
    const reachVisited = new Set();
    const reachSourcesVisited = new Set();
    const reachUncleanSources = new Set();
    const edges = [];
    const callGraph = [];
    const reachabilityFacts = [];
    const diagnostics = [...discovery.diagnostics];
    const seenConfigDiagnostics = new Set();
    const repositoryPaths = [...opts.files.map((f) => f.path), ...(opts.listingPaths ?? [])];
    const scan = new ProjectScan(visited, reachVisited, reachSourcesVisited, reachUncleanSources, edges, callGraph, reachabilityFacts, diagnostics, seenConfigDiagnostics, { baseUrls, repositoryPaths });
    for (const project of projects) {
        if (opts.testDelayMsPerProject)
            busyWaitMs(opts.testDelayMsPerProject);
        if (deadline !== undefined && Date.now() >= deadline) {
            scan.timedOut(opts.timeoutMs, projects.length);
            break;
        }
        scan.ingest(project, snapshot, opts.compiler);
    }
    diagnostics.push(...noRouteSourcesDiagnostics(projects.length, reachSourcesVisited.size));
    return {
        edges: canonicalizeEdges(edges),
        callGraph: canonicalizeCallGraph(callGraph),
        reachabilityFacts: canonicalizeReachabilityFacts(reachabilityFacts),
        coverage: {
            phase: SIDECAR_PHASE,
            complete: scan.complete && discovery.complete,
            counts: {
                ...counts,
                files_analyzed: visited.size,
                projects_analyzed: scan.projectsProcessed,
                ...multiplyListedCount(projects, snapshot),
                ...routeRegistrationCounts(scan.registrations, scan.searchedRegistrations),
            },
            budgets: deadline !== undefined ? { timeout_ms: opts.timeoutMs ?? 0 } : undefined,
            diagnostics: diagnostics.length > 0 ? canonicalizeDiagnostics(diagnostics) : undefined,
        },
        rootScopes: computeRootScopes(opts.roots, projects, snapshot, visited, opts.files, () => relativeJavaScriptImports(projects, snapshot, visited, opts.listingPaths ?? [], opts.compiler.ast)),
    };
}
/** How many route registrations the scan met and how many of them it searched to the end, each absent at zero so that a count of 0 never reads as an all-clear. */
function routeRegistrationCounts(registrations, searched) {
    return { ...(registrations > 0 ? { route_registrations: registrations } : {}), ...(searched > 0 ? { route_registrations_searched: searched } : {}) };
}
/** The one aggregate that says projects overlap, absent when none do. */
function multiplyListedCount(projects, snapshot) {
    const count = countFilesListedByMultipleProjects(projects, snapshot);
    return count > 0 ? { files_listed_by_multiple_projects: count } : {};
}
//# sourceMappingURL=analyze.js.map