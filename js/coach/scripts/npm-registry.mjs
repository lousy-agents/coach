import { createHash } from "node:crypto";
import { readFileSync } from "node:fs";
import { join } from "node:path";
import { runProgram } from "./command.mjs";
import { mainPackage, packageNames } from "./manifests.mjs";
import { versionFrom } from "./release-packages.mjs";
import { tarballName } from "./tarball-names.mjs";

/** The six packages of a release, in the order in which npm gets them: the main one last, because it needs the others. */
export function readRelease(folder, tag) {
	const version = versionFrom(tag);
	const packages = packageNames.map((name) => {
		const tarball = join(folder, tarballName(name, version));
		const content = readFileSync(tarball);
		const integrity = `sha512-${createHash("sha512").update(content).digest("base64")}`;
		const shasum = createHash("sha1").update(content).digest("hex");
		return { name, version, spec: `${name}@${version}`, tarball, integrity, shasum };
	});
	return { version, packages };
}

/** The registry gave no usable answer, which says nothing about the package. */
export class RegistryUnavailable extends Error {}

async function readJson(url, signal) {
	const giveUp = AbortSignal.any([signal, AbortSignal.timeout(30_000)]);
	try {
		const response = await fetch(url, { signal: giveUp });
		if (response.status === 404) {
			return undefined;
		}
		if (response.status === 429 || response.status >= 500) {
			throw new RegistryUnavailable(`${url} answered ${response.status}`);
		}
		if (response.ok) {
			return await response.json();
		}
		throw new Error(`${url} answered ${response.status}`);
	} catch (error) {
		signal.throwIfAborted();
		if (["TypeError", "TimeoutError", "SyntaxError"].includes(error.name)) {
			throw new RegistryUnavailable(`${url} gave no answer: ${error.cause?.message || error.cause?.code || error.message}`);
		}
		throw error;
	}
}

/** Says whether npm shows the package to everyone. Fails if npm shows this version with other content. */
export async function isPublic({ name, version, spec, integrity }, registry, signal) {
	const document = await readJson(new URL(name.replaceAll("/", "%2f"), registry), signal);
	const found = document?.versions?.[version];
	if (found && found.dist.integrity !== integrity) {
		throw new Error(`${spec} is public with other content than the package here, and npm never lets a version change`);
	}
	return Boolean(found);
}

/** Reads the version that latest has on the main package, from the address that npm itself writes tags to. */
export async function latestVersion(registry, signal) {
	const tags = await readJson(new URL(`-/package/${mainPackage.replaceAll("/", "%2f")}/dist-tags`, registry), signal);
	return tags?.latest;
}

/** Fails unless npm would write to the registry. A setting for coach's scope would win over a --registry option. */
export async function checkNpmUses(registry, signal) {
	for (const setting of ["registry", "@lousy-agents:registry"]) {
		const { stdout } = await runProgram("npm", ["config", "get", setting], { signal });
		const address = stdout.trim();
		const unset = setting !== "registry" && address === "undefined";
		if (!unset && new URL(address).href !== new URL(registry).href) {
			throw new Error(`npm would use ${address} (its setting ${setting}), not ${registry}`);
		}
	}
}
