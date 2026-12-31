import { existsSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { dirname, join } from "node:path";
import { run, runOrThrow } from "./isolation.mjs";

const coach = "@lousy-agents/coach";
const onWindows = process.platform === "win32";
const tool = (path) => [process.execPath, join(import.meta.dirname, "tools", "node_modules", path)];

export const npm = (major) => tool(`npm${major}/bin/npm-cli.js`);
const yarn1 = tool("yarn1/bin/yarn.js");
const yarn4 = tool("yarn4/bin/yarn.js");

/** Runs `coach` by name, as a user would type it, with the given folder first on the PATH. */
function runCoach({ env }, folder, args, cwd) {
	const path = [folder, env.PATH].join(onWindows ? ";" : ":");
	const command = onWindows
		? ["pwsh", "-NoProfile", "-NonInteractive", "-Command", `coach ${args.join(" ")}; exit $LASTEXITCODE`]
		: ["/bin/sh", "-c", 'exec coach "$@"', "sh", ...args];
	return run(command, { cwd, env: { ...env, PATH: path } });
}

function expectVersion({ code, stdout, stderr }, version) {
	if (code !== 0 || stdout.trim() !== version) {
		throw new Error(`coach --version ended with ${code} and printed "${stdout.trim()}", not "${version}"\n${stderr.slice(-1500)}`);
	}
}

/** Fails each case when the tool is not of the major version that the case names, which an update could change. */
function withMajor(tool, major, cases) {
	return cases.map(({ name, test }) => ({
		name,
		async test(place, context) {
			const version = (await runOrThrow([...tool, "--version"], inProject(place))).stdout.trim();
			if (!version.startsWith(`${major}.`)) {
				throw new Error(`this is version ${version}, not ${major}`);
			}
			await test(place, context);
		},
	}));
}

const localBin = ({ project }) => join(project, "node_modules", ".bin");
const inProject = (place) => ({ cwd: place.project, env: place.env });

/** A case that installs coach and then runs the installed command. */
function installed(name, install, folder) {
	return {
		name,
		async test(place, { version }) {
			await install(place);
			expectVersion(await runCoach(place, folder(place), ["--version"], place.project), version);
		},
	};
}

/** A case in which the package manager fetches coach and runs it in one command. */
function fetched(name, command) {
	return {
		name,
		async test(place, { version }) {
			expectVersion(await run(command, inProject(place)), version);
		},
	};
}

const globalFolder = ({ home }) => (onWindows ? join(home, "global") : join(home, "global", "bin"));
const installGlobally = (major, ...flags) => (place) =>
	runOrThrow([...npm(major), "install", "--global", ...flags, "--prefix", join(place.home, "global"), coach], inProject(place));

async function reinstallFromLockfile(major, place) {
	rmSync(join(place.project, "node_modules"), { recursive: true });
	await runOrThrow([...npm(major), "ci"], inProject(place));
}

function lockfileFromPublicNpm(major) {
	return {
		name: `npm ${major}: npm ci with a lockfile written against public npm`,
		async test(place, { version, registry }) {
			await runOrThrow([...npm(major), "install", "--save-dev", coach], inProject(place));
			const lockfile = join(place.project, "package-lock.json");
			const local = readFileSync(lockfile, "utf8");
			const moved = local.replaceAll(registry.url, "https://registry.npmjs.org/");
			if (moved.split("https://registry.npmjs.org/").length < 3) {
				throw new Error("the lockfile does not name both tarballs");
			}
			writeFileSync(lockfile, moved);
			place.emptyHome();
			const before = registry.log().length;
			await reinstallFromLockfile(major, place);
			expectVersion(await runCoach(place, localBin(place), ["--version"], place.project), version);
			const requests = registry.log().slice(before);
			const platform = `${process.platform}-${process.arch}`;
			for (const tarball of [`coach-${version}.tgz`, `coach-${platform}-${version}.tgz`]) {
				if (!requests.includes(tarball)) {
					throw new Error(`the local registry did not serve ${tarball}`);
				}
			}
		},
	};
}

function withoutOptionalPackages(major) {
	return {
		name: `npm ${major}: --omit=optional gives the launcher's message`,
		async test(place) {
			await runOrThrow([...npm(major), "install", "--save-dev", "--omit=optional", coach], inProject(place));
			const { code, stderr } = await runCoach(place, localBin(place), ["--version"], place.project);
			if (code !== 1 || !stderr.includes("is not installed") || !stderr.includes("--omit=optional")) {
				throw new Error(`coach ended with ${code} and printed:\n${stderr.slice(-1500)}`);
			}
		},
	};
}

function npmCases(major) {
	return withMajor(npm(major), major, [
		installed(`npm ${major}: global install`, installGlobally(major), globalFolder),
		installed(`npm ${major}: global install with --ignore-scripts`, installGlobally(major, "--ignore-scripts"), globalFolder),
		installed(
			`npm ${major}: project install, then npm ci`,
			async (place) => {
				await runOrThrow([...npm(major), "install", "--save-dev", coach], inProject(place));
				await reinstallFromLockfile(major, place);
			},
			localBin,
		),
		fetched(`npm ${major}: npm exec`, [...npm(major), "exec", "--yes", "--", coach, "--version"]),
		withoutOptionalPackages(major),
		lockfileFromPublicNpm(major),
	]);
}

function firstReport(major) {
	return {
		name: `npm ${major}: empty machine to first report`,
		async test(place, { fixture, findings }) {
			await installGlobally(major)(place);
			const args = ["codesignal", "--baseline", "--format", "json", "--no-interactive"];
			const { code, stdout, stderr } = await runCoach(place, globalFolder(place), args, fixture);
			const found = code === 0 ? JSON.parse(stdout).summary.baseline_signals : undefined;
			if (found !== findings) {
				throw new Error(`the scan ended with ${code} and ${found} findings, not ${findings}\n${stderr.slice(-1500)}`);
			}
		},
	};
}

/** pnpm may be a program, or a script that needs Node. */
const pnpmCommand = (path) => (path.endsWith("js") ? [process.execPath, path] : [path]);

const pnpmCases = (path) => [
	installed("pnpm: project install", (place) => runOrThrow([...pnpmCommand(path), "add", "--save-dev", coach], inProject(place)), localBin),
	fetched("pnpm: dlx", [...pnpmCommand(path), "dlx", coach, "--version"]),
];

const bunCases = (bun) => [
	installed("Bun: project install", (place) => runOrThrow([bun, "add", "--dev", coach], inProject(place)), localBin),
	installed(
		"Bun: global install",
		(place) => runOrThrow([bun, "add", "--global", coach], inProject(place)),
		({ home }) => join(home, ".bun", "bin"),
	),
	fetched("Bun: bunx", [bun, "x", coach, "--version"]),
];

const plugAndPlay = {
	name: "Yarn 4: Plug'n'Play",
	async test(place, { version }) {
		writeFileSync(join(place.project, "yarn.lock"), "");
		await runOrThrow([...yarn4, "add", "--dev", coach], inProject(place));
		if (!existsSync(join(place.project, ".pnp.cjs"))) {
			throw new Error("Yarn did not install in the Plug'n'Play way");
		}
		expectVersion(await run([...yarn4, "coach", "--version"], inProject(place)), version);
	},
};

const yarnCases = [
	...withMajor(yarn1, 1, [
		installed("Yarn 1: project install", (place) => runOrThrow([...yarn1, "add", "--dev", coach], inProject(place)), localBin),
	]),
	...withMajor(yarn4, 4, [
		plugAndPlay,
		installed(
			"Yarn 4: node_modules",
			(place) => {
				writeFileSync(join(place.project, "yarn.lock"), "");
				writeFileSync(join(place.project, ".yarnrc.yml"), "nodeLinker: node-modules\n");
				return runOrThrow([...yarn4, "add", "--dev", coach], inProject(place));
			},
			localBin,
		),
	]),
];

const miseCases = (mise) => [
	installed(
		"mise: npm backend",
		(place) => runOrThrow([mise, "use", "--global", `npm:${coach}@${place.version}`], inProject(place)),
		({ home }) => join(home, ".local", "share", "mise", "shims"),
	),
];

/** Installs with the Node that runs the tests, and then runs coach on the lowest Node that the package promises. */
const lowestNodeCases = (node) => [
	{
		name: "npm 11: coach on Node 24.0.0",
		async test(place, { version }) {
			await runOrThrow([...npm(11), "install", "--save-dev", coach], inProject(place));
			const env = { ...place.env, PATH: `${dirname(node)}:${place.env.PATH}` };
			const found = (await runOrThrow(["node", "--version"], { cwd: place.project, env })).stdout.trim();
			if (found !== "v24.0.0") {
				throw new Error(`node is ${found}, so this would prove nothing about Node 24.0.0`);
			}
			expectVersion(await runCoach({ ...place, env }, localBin(place), ["--version"], place.project), version);
		},
	},
];

/** The cases of each kind of machine. A suite names its tools, so that a missing one fails instead of shrinking it. */
export const suites = {
	full: {
		tools: ["pnpm", "bun", "mise", "lowest-node"],
		cases: ({ pnpm, bun, mise, "lowest-node": lowestNode }) => [
			...[11, 12].flatMap(npmCases),
			...pnpmCases(pnpm),
			...yarnCases,
			...bunCases(bun),
			...miseCases(mise),
			...lowestNodeCases(lowestNode),
			firstReport(11),
		],
	},
	portable: {
		tools: ["pnpm", "bun"],
		cases: ({ pnpm, bun }) => [...[11, 12].flatMap(npmCases), ...pnpmCases(pnpm), ...bunCases(bun), firstReport(11)],
	},
	alpine: { tools: [], cases: () => [...[11, 12].flatMap(npmCases), firstReport(11)] },
	"npm-only": { tools: [], cases: () => [11, 12].flatMap(npmCases) },
};

/** The one case that the controls repeat with a set that must fail. */
export const controlCase = () => npmCases(11)[0];
