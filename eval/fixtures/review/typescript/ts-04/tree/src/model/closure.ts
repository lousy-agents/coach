export interface Closure {
  readonly harbour: string;
  readonly from: Date;
  readonly reason: string;
}

export const HARBOUR_CODE = /^[A-Z]{2}[A-Z0-9]{3}$/;

const MOMENT = /^(\d{4}-\d{2}-\d{2})T\d{2}:\d{2}(:\d{2}(\.\d+)?)?(Z|[+-]\d{2}:\d{2})$/;

// parseMoment refuses a day such as 30 February, which Date would move to March.
function parseMoment(value: unknown): Date | undefined {
  const [text = "", day = ""] = (typeof value === "string" && MOMENT.exec(value)) || [];
  const [moment, midnight] = [new Date(text), new Date(day)];
  if (Number.isNaN(moment.getTime()) || Number.isNaN(midnight.getTime())) return undefined;
  return midnight.toISOString().startsWith(day) ? moment : undefined;
}

export function parseClosures(text: string): Closure[] {
  const value: unknown = JSON.parse(text);
  if (!Array.isArray(value)) throw new Error("closures are a JSON list");
  return value.map((item: Partial<Record<keyof Closure, unknown>> | null, index) => {
    const from = parseMoment(item?.from);
    if (typeof item?.harbour !== "string" || !HARBOUR_CODE.test(item.harbour)) throw new Error(`closure ${index + 1} needs a harbour code`);
    if (from === undefined) throw new Error(`closure ${index + 1} needs a time in "from"`);
    if (typeof item.reason !== "string") throw new Error(`closure ${index + 1} needs a reason`);
    return { harbour: item.harbour, from, reason: item.reason };
  });
}
