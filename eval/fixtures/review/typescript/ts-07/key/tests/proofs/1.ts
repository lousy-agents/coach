import { report, storeIsAvoided } from "../proof.ts";

await report(() => storeIsAvoided("src/commands/stopped.ts", "records"));
