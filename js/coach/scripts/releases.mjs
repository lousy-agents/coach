import * as noshowScan from "../../noshow-scan/scripts/manifests.mjs";
import * as coach from "./manifests.mjs";

/** The sets of packages that can be released, by the name that --release takes. */
export const releases = { coach, "noshow-scan": noshowScan };

export const releaseOption = { release: Object.keys(releases) };
