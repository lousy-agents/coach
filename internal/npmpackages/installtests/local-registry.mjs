import { spawn } from "node:child_process";
import { randomBytes } from "node:crypto";
import { copyFileSync, mkdirSync, openSync, readFileSync } from "node:fs";
import { createServer } from "node:net";
import { join } from "node:path";
import { setTimeout as wait } from "node:timers/promises";
import { sealedEnvironment } from "./isolation.mjs";

const here = import.meta.dirname;

async function freePort() {
	const server = createServer().listen(0, "127.0.0.1");
	await new Promise((resolve) => server.once("listening", resolve));
	const { port } = server.address();
	await new Promise((resolve) => server.close(resolve));
	return port;
}

async function untilReady(url, child, log) {
	for (let attempt = 0; attempt < 300 && child.exitCode === null; attempt++) {
		const ready = await fetch(new URL("-/ping", url)).then((response) => response.ok, () => false);
		if (ready) {
			return;
		}
		await wait(100);
	}
	throw new Error(`the local registry did not start: ${readFileSync(log, "utf8").slice(-2000)}`);
}

async function createUser(url) {
	const response = await fetch(new URL("-/user/org.couchdb.user:local-test", url), {
		method: "PUT",
		headers: { "content-type": "application/json" },
		body: JSON.stringify({ name: "local-test", password: randomBytes(18).toString("base64url") }),
	});
	if (!response.ok) {
		throw new Error(`the local registry refused a user: ${response.status}`);
	}
	return (await response.json()).token;
}

/** Starts an empty registry on this machine that knows only coach's packages and asks no other registry. */
export async function startRegistry(directory) {
	mkdirSync(directory, { recursive: true });
	copyFileSync(join(here, "registry.yaml"), join(directory, "config.yaml"));
	const port = await freePort();
	const url = `http://127.0.0.1:${port}/`;
	const log = join(directory, "log");
	const output = openSync(log, "w");
	const program = join(here, "tools", "node_modules", "verdaccio", "bin", "verdaccio");
	const child = spawn(
		process.execPath,
		[program, "--config", join(directory, "config.yaml"), "--listen", `127.0.0.1:${port}`],
		{ cwd: directory, env: sealedEnvironment(directory, directory), stdio: ["ignore", output, output] },
	);
	let ending;
	const ended = new Promise((resolve) => {
		child.once("exit", (code, signal) => {
			ending = signal ?? code;
			resolve();
		});
	});
	await untilReady(url, child, log);
	return {
		url,
		token: await createUser(url),
		log: () => readFileSync(log, "utf8"),
		pid: child.pid,
		expectRunning: () => {
			if (ending !== undefined) {
				throw new Error(`the local registry ended with ${ending}, so nothing after that proves anything:\n${readFileSync(log, "utf8").slice(-2000)}`);
			}
		},
		stop: async () => {
			child.kill();
			await ended;
		},
	};
}
