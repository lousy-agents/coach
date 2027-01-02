import { report } from "../services/report.ts";

async function reportCommand(folder: string): Promise<number> {
  const alerts = await report(folder);
  alerts.forEach(({ level, rule, text }) => console.log(level, rule, text));
  return alerts.some(({ level }) => level === "alarm") ? 1 : 0;
}

const [command, folder] = process.argv.slice(2);
if (command === "report" && folder !== undefined) {
  reportCommand(folder)
    .catch((error: Error) => {
      console.error(`foghorn: ${error.message}`);
      return 1;
    })
    .then((status) => {
      process.exitCode = status;
    });
} else {
  console.error("usage: foghorn report <folder>");
  process.exitCode = 2;
}
