/**
 * The platforms that noshow-scan has an npm package for. A Linux program is static, so one package serves glibc and
 * musl.
 */
export const platforms = [
	{ os: "darwin", cpu: "arm64", goos: "darwin", goarch: "arm64" },
	{ os: "darwin", cpu: "x64", goos: "darwin", goarch: "amd64" },
	{ os: "linux", cpu: "arm64", goos: "linux", goarch: "arm64" },
	{ os: "linux", cpu: "x64", goos: "linux", goarch: "amd64" },
	{ os: "win32", cpu: "arm64", goos: "windows", goarch: "arm64" },
	{ os: "win32", cpu: "x64", goos: "windows", goarch: "amd64" },
];

export const mainPackage = "@lousy-agents/noshow-scan";

const shared = {
	license: "BSD-2-Clause",
	repository: { type: "git", url: "git+https://github.com/lousy-agents/coach.git" },
	publishConfig: { access: "public" },
};

export function platformPackage({ os, cpu }) {
	return `${mainPackage}-${os}-${cpu}`;
}

/** Every package of a release, in the order to publish them: the main one last, because it needs the others. */
export const packageNames = [...platforms.map(platformPackage), mainPackage];

export function mainManifest(version) {
	return {
		name: mainPackage,
		version,
		description: "Names the noshow-scan program of this machine, for a program that runs noshow and is not written in Go",
		...shared,
		files: ["index.js", "index.d.ts"],
		main: "index.js",
		types: "index.d.ts",
		optionalDependencies: Object.fromEntries(platforms.map((platform) => [platformPackage(platform), version])),
	};
}

export function platformManifest(platform, version) {
	return {
		name: platformPackage(platform),
		version,
		description: `The ${platform.os} ${platform.cpu} program for ${mainPackage}, which is the package to install`,
		...shared,
		files: ["bin"],
		os: [platform.os],
		cpu: [platform.cpu],
		preferUnplugged: true,
	};
}
