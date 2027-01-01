import { spawn, spawnSync } from "node:child_process";
import { mkdirSync, rmSync, writeFileSync } from "node:fs";
import { delimiter, dirname, join } from "node:path";

const onWindows = process.platform === "win32";
const closedPort = "http://127.0.0.1:9";

/** Sends every host but this machine to a port that nothing listens on. */
const offline = {
	HTTPS_PROXY: closedPort,
	HTTP_PROXY: closedPort,
	https_proxy: closedPort,
	http_proxy: closedPort,
	NO_PROXY: "127.0.0.1",
	no_proxy: "127.0.0.1",
};

// Windows programs do not start without these.
const windowsNames = ["SystemRoot", "SystemDrive", "ComSpec", "PATHEXT", "windir", "ProgramFiles", "ProgramData", "PROCESSOR_ARCHITECTURE"];

function systemPath() {
	const inherited = (process.env.PATH ?? process.env.Path ?? "").split(delimiter);
	return onWindows ? inherited : inherited.filter((folder) => ["/usr/bin", "/bin", "/usr/local/bin"].includes(folder));
}

/** The little that a program needs from this machine to start, and no way to any other. */
export function sealedEnvironment(home, temporary, nodeDirectory = dirname(process.execPath)) {
	const env = {
		...offline,
		HOME: home,
		TMPDIR: temporary,
		PATH: [nodeDirectory, ...systemPath()].join(delimiter),
	};
	if (onWindows) {
		Object.assign(env, { USERPROFILE: home, TEMP: temporary, TMP: temporary });
		for (const name of windowsNames.filter((name) => process.env[name])) {
			env[name] = process.env[name];
		}
	}
	return env;
}

/** Leaves a home folder that holds nothing but npm settings, so no cache can stand in for the registry. */
export function emptyHome(directory, { url, token }) {
	const home = join(directory, "home");
	rmSync(home, { recursive: true, force: true, maxRetries: 5 });
	mkdirSync(home, { recursive: true });
	const settings = [`registry=${url}`, `@lousy-agents:registry=${url}`];
	if (token) {
		settings.push(`//${new URL(url).host}/:_authToken=${token}`);
	}
	writeFileSync(join(home, ".npmrc"), `${settings.join("\n")}\n`);
	writeFileSync(join(home, "global-npmrc"), "");
	return home;
}

/**
 * Gives one test case a home folder, caches and npm settings of its own, and nothing of the caller's. The npm settings
 * name the local registry for coach's scope too, because a line for a scope wins over the default registry.
 */
export function isolate(directory, { url, token }, nodeDirectory = dirname(process.execPath)) {
	const home = emptyHome(directory, { url, token });
	const project = join(directory, "project");
	const temporary = join(directory, "tmp");
	mkdirSync(project, { recursive: true });
	mkdirSync(temporary, { recursive: true });
	writeFileSync(join(project, "package.json"), '{ "name": "install-test", "version": "1.0.0", "private": true }\n');

	const env = {
		...sealedEnvironment(home, temporary, nodeDirectory),
		CI: "1",
		npm_config_userconfig: join(home, ".npmrc"),
		npm_config_globalconfig: join(home, "global-npmrc"),
		BUN_INSTALL: join(home, ".bun"),
		// Run by root, Yarn 1 keeps its cache outside the home folder.
		YARN_CACHE_FOLDER: join(home, "yarn-cache"),
		YARN_NPM_REGISTRY_SERVER: url,
		YARN_UNSAFE_HTTP_WHITELIST: "127.0.0.1",
		// Yarn 4 leaves out versions younger than a day, and this one is minutes old.
		YARN_NPM_MINIMAL_AGE_GATE: "0",
		YARN_ENABLE_IMMUTABLE_INSTALLS: "false",
	};
	if (onWindows) {
		Object.assign(env, { APPDATA: join(home, "AppData", "Roaming"), LOCALAPPDATA: join(home, "AppData", "Local") });
	}
	return { home, project, env };
}

/** Ends a program and all that it started: a package manager's own end would leave the command that it runs. */
function endTree(child) {
	if (onWindows) {
		spawnSync("taskkill", ["/pid", String(child.pid), "/t", "/f"]);
	} else {
		try {
			process.kill(-child.pid, "SIGKILL");
		} catch (error) {
			if (error.code !== "ESRCH") {
				throw error;
			}
		}
	}
	// A program that left the group can still hold the output open, which would delay the result for as long as it runs.
	child.stdout.destroy();
	child.stderr.destroy();
}

// Each program has a process group of its own, so an interrupt from the terminal reaches this process alone.
const running = new Set();
for (const [signal, code] of [["SIGINT", 130], ["SIGTERM", 143]]) {
	process.once(signal, () => {
		running.forEach(endTree);
		process.exit(code);
	});
}

/** Runs a program to its end, and resolves with its exit code and output. */
export function run([program, ...args], { cwd, env, timeout = 180_000 }) {
	return new Promise((resolve, reject) => {
		const child = spawn(program, args, { cwd, env, detached: !onWindows, stdio: ["ignore", "pipe", "pipe"] });
		running.add(child);
		let stdout = "";
		let stderr = "";
		child.stdout.setEncoding("utf8").on("data", (text) => (stdout += text));
		child.stderr.setEncoding("utf8").on("data", (text) => (stderr += text));
		const limit = setTimeout(() => {
			stderr += `\ntimed out after ${timeout / 1000} s`;
			endTree(child);
		}, timeout);
		child.on("error", (error) => {
			running.delete(child);
			clearTimeout(limit);
			reject(error);
		});
		child.on("close", (code, signal) => {
			running.delete(child);
			clearTimeout(limit);
			resolve({ code: code ?? signal, stdout, stderr });
		});
	});
}

export async function runOrThrow(command, options) {
	const result = await run(command, options);
	if (result.code !== 0) {
		throw new Error(`${command.join(" ")} ended with ${result.code}:\n${result.stdout.slice(-1500)}${result.stderr.slice(-1500)}`);
	}
	return result;
}
