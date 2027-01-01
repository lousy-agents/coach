import { report, storeIsAvoided } from "../proof.ts";

await report(() => storeIsAvoided("src/commands/words.ts", "projectFiles"));
