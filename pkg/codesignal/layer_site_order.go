package codesignal

import "sort"

// sortSitesProductionFirst orders import sites by path and line, a production file's before a test file's, so the first is
// the anchor of a finding that both make.
func sortSitesProductionFirst(sites []string, testOnly func(path string) bool) {
	isTest := func(site string) bool { return testOnly != nil && testOnly(parseSiteLocation(site).Path) }
	sort.SliceStable(sites, func(i, j int) bool {
		if ti, tj := isTest(sites[i]), isTest(sites[j]); ti != tj {
			return !ti
		}
		return sites[i] < sites[j]
	})
}
