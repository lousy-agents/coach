import { report } from "../proof.ts";

await report(async () => {
  const { fullestFirst } = await import("../../src/services/summary.ts");
  const rooms = [{ room: "b", boxes: 1, items: 1 }, { room: "a", boxes: 1, items: 8 }];
  fullestFirst(rooms);
  return rooms[0]?.room === "b";
});
