/** ReachabilityFactWire.algorithm_version's fixed value for this sidecar's
 * possible-call-reachability extraction, distinct from Go's
 * "go-source-sink-registry@1" (pkg/projectmodel.ReachabilityAlgorithm)
 * since the two traversal implementations evolve independently. */
export declare const REACHABILITY_ALGORITHM = "ts-source-sink-registry@2";
/** ReachabilityFactWire.backend's fixed value for every fact this sidecar
 * emits, kept identical to Coverage.phase (SIDECAR_PHASE) so a consumer can
 * attribute a fact to "this TS sidecar" the same way it attributes
 * coverage. */
export declare const REACHABILITY_BACKEND = "ts_project_sidecar";
/** ReachabilityFactWire.confidence's only value this sidecar produces:
 * every Path hop is a single directly-resolved call (Checker.getResolvedSignature
 * succeeded), never a guess through a dynamic import, an unresolved external
 * type, or a type-only binding -- see reachability.ts's gap diagnostics for
 * those excluded paths. The one caveat: a union-typed receiver (e.g.
 * `PrismaClient | Other`) still resolves to a single signature via
 * TypeScript's own overload-resolution "best guess", so a call through such
 * a receiver is reported the same as any other resolved_direct call. */
export declare const CONFIDENCE_RESOLVED_DIRECT = "resolved_direct";
/** ReachabilityFactWire.confidence for a fact whose route, or whose sink, was recognised by where a binding comes from (an
 * import of express or of @prisma/client) because that package's types were not in the snapshot. The call path is as direct
 * as a resolved one; what was inferred is what the registration or the client is. */
export declare const CONFIDENCE_SPECIFIER_MATCHED = "specifier_matched";
/**
 * Property names on a route-registration receiver this sidecar recognizes
 * as an HTTP-verb-shaped registration call, e.g. `app.get(path, handler)`.
 * Matching is structural (the receiver's checker-resolved type must
 * actually have a property of this name -- see isRouteRegistrationCall in
 * reachability.ts), not a literal import of any specific framework, so a
 * locally declared interface shaped like Express/Koa/Fastify's router
 * still matches without importing those packages.
 */
export declare const ROUTE_REGISTRATION_METHODS: ReadonlySet<string>;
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
export declare const REACHABILITY_SINK_CLASSES: readonly SinkClassPattern[];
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
export declare function sinkNodeId(className: string, methodName: string, declaringVirtualPath: string): string | undefined;
/** The sink node ID for a registry class and method, without asking where the class was declared: the caller read the class
 * from the package that names it, by the origin of a binding. */
export declare function registrySinkNodeId(className: string, methodName: string): string | undefined;
export declare const GAP_DYNAMIC_IMPORT = "ts_reachability_dynamic_import_gap";
export declare const GAP_UNRESOLVED_HANDLER = "ts_reachability_unresolved_handler_gap";
export declare const GAP_LOCAL_CALL_NOT_FOLLOWED = "ts_reachability_local_call_not_followed_gap";
export declare const GAP_TYPE_ONLY = "ts_reachability_type_only_gap";
export declare const GAP_UNRESOLVED_TYPE = "ts_reachability_unresolved_type_gap";
export declare const GAP_UNESTABLISHED_IMPORT = "ts_reachability_unestablished_import_gap";
export declare const GAP_STANDARD_LIBRARY = "ts_reachability_standard_library_gap";
export declare const GAP_UNTRACED_ROUTE_RECEIVER = "ts_reachability_untraced_route_receiver_gap";
/** A route registration on a receiver the types trace, whose path is a string the scan cannot read, so it cannot tell the
 * call from a cache read or an HTTP client's get with a callback. */
export declare const GAP_UNREAD_ROUTE_PATH = "ts_reachability_unread_route_path_gap";
/** A route registration on a receiver whose binding came through more first-party re-exports than the search follows
 * (ORIGIN_HOP_CAP), so it could not be told from, or traced to, an Express application. */
export declare const GAP_SPECIFIER_HOP_CAP = "ts_reachability_specifier_hop_cap_gap";
/** A resolved call that names a registry sink method on a value of the sink class's type, whose declaration the registry
 * does not match. Recognising such a sink by its origin would report it as a finding instead. */
export declare const GAP_UNMATCHED_SINK_CALL = "ts_reachability_unmatched_sink_call_gap";
/** Raised once per registry framework package (REACHABILITY_FRAMEWORK_PACKAGES) a program imports while that package's
 * types did not resolve. pkg/projectmodel mirrors it as TSFrameworkTypesUnavailable; it is not a per-hop gap, so it is
 * kept out of REACHABILITY_GAP_DIAGNOSTIC_CODES and the Go side decides which phase it degrades. */
export declare const FRAMEWORK_TYPES_UNAVAILABLE = "ts_reachability_framework_types_unavailable";
/** Raised once per run whose reachability walk entered no route handler, so a layer-bypass search over it searched
 * nothing. pkg/projectmodel mirrors it as TSNoRouteSources; like FRAMEWORK_TYPES_UNAVAILABLE it is not a per-hop gap, and
 * the Go side keeps it only when a bypass search was requested. */
export declare const NO_ROUTE_SOURCES = "ts_reachability_no_route_sources";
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
export declare const REACHABILITY_FRAMEWORK_PACKAGES: readonly FrameworkPackage[];
/** Every REACHABILITY_GAP_DIAGNOSTIC_CODES member above, for the Go-side
 * parity test to enumerate (see the doc comment above). */
export declare const REACHABILITY_GAP_DIAGNOSTIC_CODES: readonly ["ts_reachability_dynamic_import_gap", "ts_reachability_unresolved_handler_gap", "ts_reachability_local_call_not_followed_gap", "ts_reachability_type_only_gap", "ts_reachability_unresolved_type_gap", "ts_reachability_unestablished_import_gap", "ts_reachability_standard_library_gap", "ts_reachability_untraced_route_receiver_gap", "ts_reachability_unread_route_path_gap", "ts_reachability_unmatched_sink_call_gap", "ts_reachability_specifier_hop_cap_gap"];
/** Methods a call on a receiver the types do not trace is treated as registering a route with: the route registration methods,
 * and use, which mounts middleware or a router at a path. */
export declare const UNTRACED_ROUTE_METHODS: ReadonlySet<string>;
export {};
//# sourceMappingURL=reachability-registry.d.ts.map