/**
 * Pinned, deterministic registries reachability.ts matches against -- the
 * TypeScript-side counterpart of pkg/projectmodel's
 * ReachabilitySinkPatterns (go_reachability.go). This is registry policy,
 * not data derived from a snapshot: extending it is a deliberate
 * versioning decision (bump REACHABILITY_ALGORITHM alongside any change
 * here), matching the Go side's own doc comment.
 */
import { SIDECAR_PHASE } from "./protocol.js";
import { VIRTUAL_ROOT } from "./vfs.js";

/** ReachabilityFactWire.algorithm_version's fixed value for this sidecar's
 * possible-call-reachability extraction, distinct from Go's
 * "go-source-sink-registry@1" (pkg/projectmodel.ReachabilityAlgorithm)
 * since the two traversal implementations evolve independently. */
export const REACHABILITY_ALGORITHM = "ts-source-sink-registry@2";

/** ReachabilityFactWire.backend's fixed value for every fact this sidecar
 * emits, kept identical to Coverage.phase (SIDECAR_PHASE) so a consumer can
 * attribute a fact to "this TS sidecar" the same way it attributes
 * coverage. */
export const REACHABILITY_BACKEND = SIDECAR_PHASE;

/** ReachabilityFactWire.confidence's only value this sidecar produces:
 * every Path hop is a single directly-resolved call (Checker.getResolvedSignature
 * succeeded), never a guess through a dynamic import, an unresolved external
 * type, or a type-only binding -- see reachability.ts's gap diagnostics for
 * those excluded paths. The one caveat: a union-typed receiver (e.g.
 * `PrismaClient | Other`) still resolves to a single signature via
 * TypeScript's own overload-resolution "best guess", so a call through such
 * a receiver is reported the same as any other resolved_direct call. */
export const CONFIDENCE_RESOLVED_DIRECT = "resolved_direct";

/** ReachabilityFactWire.confidence for a fact whose route, or whose sink, was recognised by where a binding comes from (an
 * import of express or of @prisma/client) because that package's types were not in the snapshot. The call path is as direct
 * as a resolved one; what was inferred is what the registration or the client is. */
export const CONFIDENCE_SPECIFIER_MATCHED = "specifier_matched";

/**
 * Property names on a route-registration receiver this sidecar recognizes
 * as an HTTP-verb-shaped registration call, e.g. `app.get(path, handler)`.
 * Matching is structural (the receiver's checker-resolved type must
 * actually have a property of this name -- see isRouteRegistrationCall in
 * reachability.ts), not a literal import of any specific framework, so a
 * locally declared interface shaped like Express/Koa/Fastify's router
 * still matches without importing those packages.
 */
export const ROUTE_REGISTRATION_METHODS: ReadonlySet<string> = new Set(["get", "post", "put", "patch", "delete", "all"]);

interface SinkClassPattern {
  className: string;
  /** The declaring class's source file must resolve through the
   * snapshot's node_modules mirror for a package of this name (see
   * vfs.ts's package-mirroring) -- an unrelated in-snapshot class that
   * merely shares className is never mistaken for the real client. */
  moduleSpecifier: string;
  methods: ReadonlySet<string>;
}

/**
 * Known ORM/DB-client-shaped sinks, keyed by declaring class name plus the
 * module it must resolve through. A resolved method call whose
 * Checker.getResolvedSignature declaration lives inside one of these
 * classes, imported from the matching moduleSpecifier, under one of the
 * listed method names, is a reachability sink -- mirroring how Go's
 * ReachabilitySinkPatterns pins concrete `(*database/sql.DB).Exec`-shaped
 * strings rather than deriving them from the snapshot.
 */
export const REACHABILITY_SINK_CLASSES: readonly SinkClassPattern[] = [
  {
    className: "PrismaClient",
    moduleSpecifier: "@prisma/client",
    methods: new Set([
      "findMany",
      "findFirst",
      "findFirstOrThrow",
      "findUnique",
      "findUniqueOrThrow",
      "create",
      "createMany",
      "createManyAndReturn",
      "update",
      "updateMany",
      "updateManyAndReturn",
      "upsert",
      "delete",
      "deleteMany",
      "aggregate",
      "count",
      "groupBy",
      "$queryRaw",
      "$queryRawUnsafe",
      "$executeRaw",
      "$executeRawUnsafe",
    ]),
  },
];

/**
 * Renders (className, methodName) as a sink node ID when the pair matches
 * REACHABILITY_SINK_CLASSES *and* declaringVirtualPath (the resolved
 * method declaration's own source file, pre-unmirror) resolves through
 * the pattern's moduleSpecifier in the snapshot's node_modules mirror --
 * e.g. `(PrismaClient).findMany`. The `(<class>).<method>` shape is the
 * general convention for every resolved method-call sink this sidecar
 * emits, not a fixture-specific literal -- it falls out of whichever
 * class/method pair the registry matches.
 */
export function sinkNodeId(className: string, methodName: string, declaringVirtualPath: string): string | undefined {
  const pattern = REACHABILITY_SINK_CLASSES.find((p) => p.className === className);
  if (!pattern || !declaringVirtualPath.startsWith(`${VIRTUAL_ROOT}/node_modules/${pattern.moduleSpecifier}/`)) return undefined;
  return registrySinkNodeId(className, methodName);
}

/** The sink node ID for a registry class and method, without asking where the class was declared: the caller read the class
 * from the package that names it, by the origin of a binding. */
export function registrySinkNodeId(className: string, methodName: string): string | undefined {
  const pattern = REACHABILITY_SINK_CLASSES.find((p) => p.className === className);
  return pattern?.methods.has(methodName) ? `(${className}).${methodName}` : undefined;
}

// Every diagnostic code reachability.ts's recordGapDiagnostic call sites
// can emit, each meaning "one hop's reachability was deliberately left
// unverified by this depth-1 walk," never an import/config/budget
// failure. pkg/projectmodel/ts_reachability.go's
// tsReachabilityGapDiagnosticCodes must mirror REACHABILITY_GAP_DIAGNOSTIC_CODES
// below exactly -- guarded by TestReachabilityGapDiagnosticCodeParity in
// pkg/projectmodel/wire_parity_test.go, since Go cannot import this file
// and a code missing from that Go-side set makes BuildTypeScriptReachability/
// BuildTypeScriptLayerBypass silently report Coverage.Complete: true for a
// genuinely unverified hop.
export const GAP_DYNAMIC_IMPORT = "ts_reachability_dynamic_import_gap";
export const GAP_UNRESOLVED_HANDLER = "ts_reachability_unresolved_handler_gap";
export const GAP_LOCAL_CALL_NOT_FOLLOWED = "ts_reachability_local_call_not_followed_gap";
export const GAP_TYPE_ONLY = "ts_reachability_type_only_gap";
export const GAP_UNRESOLVED_TYPE = "ts_reachability_unresolved_type_gap";
export const GAP_UNESTABLISHED_IMPORT = "ts_reachability_unestablished_import_gap";
export const GAP_STANDARD_LIBRARY = "ts_reachability_standard_library_gap";
export const GAP_UNTRACED_ROUTE_RECEIVER = "ts_reachability_untraced_route_receiver_gap";
/** A route registration on a receiver the types trace, whose path is a string the scan cannot read, so it cannot tell the
 * call from a cache read or an HTTP client's get with a callback. */
export const GAP_UNREAD_ROUTE_PATH = "ts_reachability_unread_route_path_gap";
/** A route registration on a receiver whose binding came through more first-party re-exports than the search follows
 * (ORIGIN_HOP_CAP), so it could not be told from, or traced to, an Express application. */
export const GAP_SPECIFIER_HOP_CAP = "ts_reachability_specifier_hop_cap_gap";
/** A resolved call that names a registry sink method on a value of the sink class's type, whose declaration the registry
 * does not match. Recognising such a sink by its origin would report it as a finding instead. */
export const GAP_UNMATCHED_SINK_CALL = "ts_reachability_unmatched_sink_call_gap";

/** Raised once per registry framework package (REACHABILITY_FRAMEWORK_PACKAGES) a program imports while that package's
 * types did not resolve. pkg/projectmodel mirrors it as TSFrameworkTypesUnavailable; it is not a per-hop gap, so it is
 * kept out of REACHABILITY_GAP_DIAGNOSTIC_CODES and the Go side decides which phase it degrades. */
export const FRAMEWORK_TYPES_UNAVAILABLE = "ts_reachability_framework_types_unavailable";

/** Raised once per run whose reachability walk entered no route handler, so a layer-bypass search over it searched
 * nothing. pkg/projectmodel mirrors it as TSNoRouteSources; like FRAMEWORK_TYPES_UNAVAILABLE it is not a per-hop gap, and
 * the Go side keeps it only when a bypass search was requested. */
export const NO_ROUTE_SOURCES = "ts_reachability_no_route_sources";

interface FrameworkPackage {
  packageName: string;
  /** "route" for a package whose app or router registers routes, "sink" for one whose client is a data-layer sink. */
  role: "route" | "sink";
  /** Exports the registry recognises the package through, which have to resolve to a declaration for its types to count
   * as available: a package whose declarations re-export something absent, such as @prisma/client without its generated
   * client, is not. */
  requiredExports: readonly string[];
  /** What the search could not do without the package's types, completing "types for <package> were not available to
   * the scan; ...". */
  unsearched: string;
}

/** Packages whose routes or sinks the reachability search recognises only through their types. */
export const REACHABILITY_FRAMEWORK_PACKAGES: readonly FrameworkPackage[] = [
  { packageName: "express", role: "route", requiredExports: [], unsearched: "routes registered on it were not searched" },
  { packageName: "fastify", role: "route", requiredExports: [], unsearched: "routes registered on it were not searched" },
  ...REACHABILITY_SINK_CLASSES.map((sink) => ({
    packageName: sink.moduleSpecifier,
    role: "sink" as const,
    requiredExports: [sink.className],
    unsearched: "calls through it were not searched for the data layer",
  })),
];

/** Every REACHABILITY_GAP_DIAGNOSTIC_CODES member above, for the Go-side
 * parity test to enumerate (see the doc comment above). */
export const REACHABILITY_GAP_DIAGNOSTIC_CODES = [
  GAP_DYNAMIC_IMPORT,
  GAP_UNRESOLVED_HANDLER,
  GAP_LOCAL_CALL_NOT_FOLLOWED,
  GAP_TYPE_ONLY,
  GAP_UNRESOLVED_TYPE,
  GAP_UNESTABLISHED_IMPORT,
  GAP_STANDARD_LIBRARY,
  GAP_UNTRACED_ROUTE_RECEIVER,
  GAP_UNREAD_ROUTE_PATH,
  GAP_UNMATCHED_SINK_CALL,
  GAP_SPECIFIER_HOP_CAP,
] as const;

/** Methods a call on a receiver the types do not trace is treated as registering a route with: the route registration methods,
 * and use, which mounts middleware or a router at a path. */
export const UNTRACED_ROUTE_METHODS: ReadonlySet<string> = new Set([...ROUTE_REGISTRATION_METHODS, "use"]);
