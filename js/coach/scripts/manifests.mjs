/** The machines that coach has an npm package for, and the release archive that holds each one's binary. */
export const platforms = [
	{ os: "darwin", cpu: "arm64", goos: "darwin", goarch: "arm64", archive: "coach_darwin_arm64.tar.gz", executable: "coach" },
	{ os: "darwin", cpu: "x64", goos: "darwin", goarch: "amd64", archive: "coach_darwin_x86_64.tar.gz", executable: "coach" },
	{ os: "linux", cpu: "arm64", goos: "linux", goarch: "arm64", archive: "coach_linux_arm64.tar.gz", executable: "coach" },
	{ os: "linux", cpu: "x64", goos: "linux", goarch: "amd64", archive: "coach_linux_x86_64.tar.gz", executable: "coach" },
	{ os: "win32", cpu: "x64", goos: "windows", goarch: "amd64", archive: "coach_windows_x86_64.zip", executable: "coach.exe" },
];

export const mainPackage = "@lousy-agents/coach";

const shared = {
	license: "BSD-2-Clause",
	repository: { type: "git", url: "git+https://github.com/lousy-agents/coach.git" },
	files: ["bin"],
	publishConfig: { access: "public" },
};

function platformPackage({ os, cpu }) {
	return `${mainPackage}-${os}-${cpu}`;
}

export function mainManifest(version) {
	return {
		name: mainPackage,
		version,
		description:
			"Reports structural risk in Go and TypeScript code before a person reads the diff: complex functions, hidden input changes, and broken layer rules",
		keywords: [
			"cli",
			"code-review",
			"static-analysis",
			"code-quality",
			"complexity",
			"architecture",
			"go",
			"golang",
			"typescript",
			"coding-agent",
			"claude-code",
			"codex",
			"github-copilot",
		],
		...shared,
		bin: { coach: "bin/coach.js" },
		engines: { node: ">=24" },
		optionalDependencies: Object.fromEntries(platforms.map((platform) => [platformPackage(platform), version])),
	};
}

export function platformManifest(platform, version) {
	return {
		name: platformPackage(platform),
		version,
		description: `The ${platform.os} ${platform.cpu} binary for ${mainPackage}, which is the package to install`,
		...shared,
		os: [platform.os],
		cpu: [platform.cpu],
		preferUnplugged: true,
	};
}

/** Every package of a release, in the order to publish them: the main one last, because it needs the others. */
export const packageNames = [...platforms.map(platformPackage), mainPackage];
