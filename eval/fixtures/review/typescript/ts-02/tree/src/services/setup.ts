import { folderName, menuText, parseEvent } from "../model/event.ts";
import { makeFolder, namesIn, readEventFile, writeInFolder } from "../stores/eventFolder.ts";
import { openSheet } from "../stores/sheetClient.ts";

export async function setup(eventPath: string): Promise<void> {
  const event = parseEvent(await readEventFile(eventPath));
  const folder = folderName(event.title);
  const present = await namesIn(folder);
  if (present === null) await makeFolder(folder);
  if (!present?.includes("menu.md")) await writeInFolder(folder, "menu.md", menuText(event));
  if (!present?.includes("sheet.txt")) await writeInFolder(folder, "sheet.txt", `${await openSheet(event.title)}\n`);
}
