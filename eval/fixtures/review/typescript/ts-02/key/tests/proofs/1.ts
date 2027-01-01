import { report, storeIsAvoided } from "../proof.ts";

await report(() => storeIsAvoided("src/commands/stepLine.ts", "sheetClient"));
