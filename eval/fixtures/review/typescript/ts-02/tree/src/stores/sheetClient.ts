export function sheetService(): string {
  const address = process.env.POTLUCK_SHEETS;
  if (address === undefined || address === "") throw new Error("set POTLUCK_SHEETS to the address of the sign-up service");
  return address.replace(/\/$/, "");
}

export async function openSheet(title: string): Promise<string> {
  const response = await fetch(`${sheetService()}/sheets`, {
    method: "POST",
    headers: { "content-type": "application/json" },
    body: JSON.stringify({ title }),
    signal: AbortSignal.timeout(10_000),
  });
  if (!response.ok) throw new Error(`the sign-up service answered ${response.status}`);
  const { id } = (await response.json()) as { id?: unknown };
  if (typeof id !== "string") throw new Error("the sign-up service gave no sheet ID");
  return id;
}
