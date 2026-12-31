#!/usr/bin/env node
"use strict";

const { spawn } = require("node:child_process");
const { accessSync, closeSync, constants: fileModes, openSync, readSync } = require("node:fs");
const { constants } = require("node:os");
const { toNamespacedPath } = require("node:path");
const { name, version, optionalDependencies } = require("../package.json");

const onWindows = process.platform === "win32";
const target = `${process.platform}-${process.arch}`;
const platformPackage = `${name}-${target}`;
const executable = onWindows ? "bin/coach.exe" : "bin/coach";
// Windows starts no program from an ordinary path this long. Package managers with deep folders, such as pnpm, reach it.
const longWindowsPath = 260;
const installAgain = [
	`Delete node_modules and install again. For a global install, uninstall ${name} and install it again.`,
	"If that does not help, clear the package manager's cache and repeat it.",
];

function fail(...lines) {
	console.error(lines.map((line) => `coach: ${line}`).join("\n"));
	process.exit(1);
}

function resolveInstalled(file) {
	try {
		return require.resolve(`${platformPackage}/${file}`);
	} catch {
		return undefined;
	}
}

function installedVersion() {
	const manifest = resolveInstalled("package.json");
	if (!manifest) {
		fail(
			`${platformPackage} is not installed, so there is no binary to run.`,
			"If you left out optional packages, with a flag such as --omit=optional or --no-optional or with a setting, undo that.",
			"Then delete node_modules and install again. That also helps if it came from another operating system or CPU.",
			`If that does not help, run npm install ${name}@${version}, with -g if you installed coach globally.`,
		);
	}
	return require(manifest).version;
}

function isProgram(file) {
	const start = Buffer.alloc(4);
	const descriptor = openSync(file, "r");
	try {
		readSync(descriptor, start, 0, start.length, 0);
	} finally {
		closeSync(descriptor);
	}
	const [elf, machO, windows] = ["7f454c46", "cffaedfe", "4d5a"];
	return [elf, machO, windows].some((format) => start.toString("hex").startsWith(format));
}

function findBinary() {
	if (!Object.hasOwn(optionalDependencies, platformPackage)) {
		const targets = Object.keys(optionalDependencies).map((dependency) => dependency.slice(`${name}-`.length));
		fail(`there is no npm build for ${target}.`, `Builds exist for ${targets.join(", ")}.`);
	}
	const installed = installedVersion();
	if (installed !== version) {
		fail(
			`${platformPackage} is version ${installed}, but ${name} is version ${version}.`,
			`Install both again: npm install ${name}@${version}, with -g if you installed coach globally.`,
		);
	}
	const file = resolveInstalled(executable);
	if (!file) {
		fail(`${platformPackage} is installed without its file ${executable}. Antivirus software can remove it.`, ...installAgain);
	}
	return onWindows && file.length >= longWindowsPath ? toNamespacedPath(file) : file;
}

function replaceProcess(binary, args) {
	accessSync(binary, fileModes.X_OK);
	process.execve(binary, [binary, ...args], process.env);
}

function runAsChild(binary, args) {
	// Handlers come first: a signal that arrived between the spawn and the handler would end the launcher alone.
	for (const signal of ["SIGINT", "SIGTERM", "SIGHUP", "SIGQUIT", "SIGBREAK"]) {
		process.on(signal, () => {
			// A Windows console sends its events to coach too, and kill() there would end coach before it can clean up.
			if (!onWindows) {
				child.kill(signal);
			}
		});
	}
	const child = spawn(binary, args, { stdio: "inherit" });
	child.on("error", (error) => failToStart(binary, error));
	child.on("exit", (code, signal) => process.exit(signal ? 128 + constants.signals[signal] : code));
}

function failToStart(binary, error) {
	fail(`could not start ${binary}: ${error.message}`);
}

function start(binary, args) {
	try {
		// Node 20 hands a file of no known format to a shell, which can succeed without running anything. Later versions
		// end in execve with a core dump, which can't be caught, so the likely causes are ruled out before it.
		if (!isProgram(binary)) {
			fail(`${binary} is damaged: it is not a program.`, ...installAgain);
		}
		if (!onWindows && typeof process.execve === "function") {
			replaceProcess(binary, args);
		} else {
			runAsChild(binary, args);
		}
	} catch (error) {
		failToStart(binary, error);
	}
}

start(findBinary(), process.argv.slice(2));
