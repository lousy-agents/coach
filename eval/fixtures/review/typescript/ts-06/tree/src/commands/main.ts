import { sync } from "../services/sync.ts";

const [command, folder, ...extra] = process.argv.slice(2);

if (command !== "sync" || folder === undefined || extra.length > 0) {
  console.error("usage: quartermaster sync <folder>");
  process.exitCode = 2;
} else {
  await sync(folder).then(
    (lines) => lines.forEach((line) => console.log(line)),
    (error: Error) => {
      console.error(`quartermaster: ${error.message}`);
      process.exitCode = 1;
    },
  );
}
