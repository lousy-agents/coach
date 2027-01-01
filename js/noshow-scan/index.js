"use strict";

const { existsSync } = require("node:fs");
const { join, sep, toNamespacedPath } = require("node:path");
const { name, version, optionalDependencies } = require("./package.json");

// Windows starts no program from an ordinary path this long.
const longWindowsPath = 260;

function refuse(code, message) {
	throw Object.assign(new Error(`${name}: ${message}`), { code });
}

// Only the install that this file is part of is searched: module.paths holds neither NODE_PATH nor the folders in the
// home directory that require also reads, and the folders above the outermost node_modules are left out, because a
// repository can hold a whole install. Yarn Plug'n'Play has no such folders, and its require is strict.
function installedManifest(dependency) {
	if (!process.versions.pnp) {
		const parts = __dirname.split(sep);
		const outermost = parts.slice(0, parts.indexOf("node_modules") + 1).join(sep);
		return module.paths
			.filter((folder) => outermost && (folder === outermost || folder.startsWith(outermost + sep)))
			.map((folder) => join(folder, dependency, "package.json"))
			.find((file) => existsSync(file));
	}
	try {
		return require.resolve(`${dependency}/package.json`);
	} catch {
		return undefined;
	}
}

function versionIn(manifest, dependency) {
	try {
		return require(manifest).version;
	} catch {
		return refuse("NOSHOW_SCAN_DAMAGED_PACKAGE", `${manifest} cannot be read. Delete ${dependency} and install again.`);
	}
}

function binaryPath() {
	const target = `${process.platform}-${process.arch}`;
	const dependency = `${name}-${target}`;
	if (!Object.hasOwn(optionalDependencies, dependency)) {
		const targets = Object.keys(optionalDependencies).map((known) => known.slice(`${name}-`.length));
		refuse("NOSHOW_SCAN_UNSUPPORTED_PLATFORM", `there is no npm build for ${target}. Builds exist for ${targets.join(", ")}.`);
	}
	const manifest = installedManifest(dependency);
	if (!manifest) {
		refuse(
			"NOSHOW_SCAN_NOT_INSTALLED",
			`${dependency} is not installed. If you left out optional packages, with --omit=optional, --no-optional or a setting, ` +
				"undo that and install again. That also helps if node_modules came from another operating system or CPU.",
		);
	}
	const installed = versionIn(manifest, dependency);
	if (installed !== version) {
		refuse("NOSHOW_SCAN_VERSION_MISMATCH", `${dependency} is version ${installed}, not ${version}. Install again.`);
	}
	const program = join(manifest, "..", "bin", process.platform === "win32" ? "noshow-scan.exe" : "noshow-scan");
	if (!existsSync(program)) {
		refuse("NOSHOW_SCAN_MISSING_PROGRAM", `${program} is missing. Antivirus software can remove it. Install again.`);
	}
	return process.platform === "win32" && program.length >= longWindowsPath ? toNamespacedPath(program) : program;
}

exports.binaryPath = binaryPath;
