export interface Item {
  code: string;
  goods: string;
  tonnes: number;
}

export interface CargoList {
  ship: string;
  items: Item[];
}

export function parseCargoList(text: string): CargoList {
  const { ship, items } = JSON.parse(text) as Partial<CargoList>;
  if (typeof ship !== "string" || !Array.isArray(items)) throw new Error("a cargo list has a ship and items");
  for (const { code, goods, tonnes } of items) {
    if (typeof code !== "string" || typeof goods !== "string") throw new Error(`an item of ${ship} has no code or goods`);
    if (!Number.isFinite(tonnes) || tonnes < 0) throw new Error(`${code} of ${ship} has no weight`);
  }
  return { ship, items };
}

export const itemLine = ({ code, goods, tonnes }: Item): string => `${code} ${goods} ${tonnes.toFixed(3)} t`;
