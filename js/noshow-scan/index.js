"use strict";

const { existsSync } = require("node:fs");
const { join, toNamespacedPath } = require("node:path");
const { name, version, optionalDependencies } = require("./package.json");

// Windows starts no program from an ordinary path this long.
const longWindowsPath = 260;

function refuse(code, message) {
	throw Object.assign(new Error(`${name}: ${message}`), { code });
}

// Node's require also searches NODE_PATH and folders in the home directory. module.paths holds neither, only the
// node_modules folders from this file's own up to the root of the disk, so a platform package hoisted above this one is
// found. Yarn Plug'n'Play has no such folders, and its require is strict.
function installedManifest(dependency) {
	if (!process.versions.pnp) {
		return module.paths.map((folder) => join(folder, dependency, "package.json")).find((file) => existsSync(file));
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
