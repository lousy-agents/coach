import { findNotes } from "../services/findNotes.ts";

const USAGE = "usage: trailhead find <folder>...";

async function find(folders: readonly string[]): Promise<number> {
  for (const folder of folders) {
    for (const note of await findNotes(folder)) console.log(note);
  }
  return 0;
}

const [command, ...folders] = process.argv.slice(2);
if (command !== "find" || folders.length === 0) {
  console.error(USAGE);
  process.exitCode = 2;
} else {
  try {
    process.exitCode = await find(folders);
  } catch (error) {
    console.error(`trailhead: ${error instanceof Error ? error.message : String(error)}`);
    process.exitCode = 1;
  }
}
