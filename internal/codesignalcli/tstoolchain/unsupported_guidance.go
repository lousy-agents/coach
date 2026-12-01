package tstoolchain

// UnsupportedTypescriptGuidance is what Coach tells a user whose installed TypeScript is outside the supported set and
// who has no supported compiler to scan with. declared is the project's declared range, or "" when the project declares
// no TypeScript at all, which takes the variant wording.
func UnsupportedTypescriptGuidance(declared, installed string) string {
	const globalPin = "That is a global mise pin: a bare tsc outside projects with their own pin becomes 7.0.2; undo with mise unuse -g npm:typescript. If mise is not installed: https://mise.jdx.dev/getting-started.html"
	if declared == "" {
		return "Coach analyses with TypeScript 7.0.2; this project does not declare typescript. To scan it without changing package.json, the lockfile or node_modules, run: mise use -g npm:typescript@7.0.2, then rerun this scan. " + globalPin
	}
	return "Coach analyses with TypeScript 7.0.2. This project declares " + declared + " (installed " + installed + "). To scan it without changing the project, make 7.0.2 available through mise: mise use -g npm:typescript@7.0.2. " + globalPin
}
