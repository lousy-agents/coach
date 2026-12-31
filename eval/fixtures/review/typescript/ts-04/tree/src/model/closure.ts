export interface Closure {
  readonly harbour: string;
  readonly from: Date;
  readonly reason: string;
}

export const HARBOUR_CODE = /^[A-Z]{2}[A-Z0-9]{3}$/;

export function parseClosures(text: string): Closure[] {
  const value: unknown = JSON.parse(text);
  if (!Array.isArray(value)) throw new Error("closures are a JSON list");
  return value.map((item: Partial<Record<keyof Closure, unknown>> | null, index) => {
    const from = new Date(typeof item?.from === "string" ? item.from : Number.NaN);
    if (typeof item?.harbour !== "string" || !HARBOUR_CODE.test(item.harbour)) throw new Error(`closure ${index + 1} needs a harbour code`);
    if (Number.isNaN(from.getTime())) throw new Error(`closure ${index + 1} needs a time in "from"`);
    if (typeof item.reason !== "string") throw new Error(`closure ${index + 1} needs a reason`);
    return { harbour: item.harbour, from, reason: item.reason };
  });
}
