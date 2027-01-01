import { report, storeIsAvoided } from "../proof.ts";

await report(() => storeIsAvoided("src/commands/notices.ts", "folderList"));
