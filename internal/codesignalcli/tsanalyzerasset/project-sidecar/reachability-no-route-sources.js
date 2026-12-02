import { NO_ROUTE_SOURCES } from "./reachability-registry.js";
import { describeEnteredRegistrations } from "./reachability-route-shape.js";
/** The run-wide cause for a walk over at least one project that entered no route handler, or none when one was entered or
 * no project was walked. */
export function noRouteSourcesDiagnostics(projectsWalked, sourcesEntered) {
    if (projectsWalked === 0 || sourcesEntered > 0)
        return [];
    return [{
            code: NO_ROUTE_SOURCES,
            message: "the scan entered no route handler, so the layer-bypass search had nothing to search. " +
                `It enters ${describeEnteredRegistrations()}; routes declared by files are not registrations it reads. ` +
                "To clear this, run without --fail-on-incomplete-coverage, or remove required_layer, which turns the bypass search off.",
        }];
}
//# sourceMappingURL=reachability-no-route-sources.js.map