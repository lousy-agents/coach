export type Level = "alarm" | "notice";

export interface Reading {
  readonly place: string;
  readonly view?: number;
  readonly wind?: number;
  readonly water?: number;
}

export interface Alert {
  rule: string;
  level: Level;
  text: string;
}

interface Rule {
  readonly level: Level;
  readonly broken: (reading: Reading) => string | false;
}

export const RULES: Readonly<Record<string, Rule>> = {
  "fog/dense": { level: "alarm", broken: ({ view = Infinity }) => view < 200 && `${view} m` },
  "wind/gale": { level: "alarm", broken: ({ wind = 0 }) => wind >= 17.2 && `${wind} m/s` },
  "tide/low": { level: "notice", broken: ({ water = Infinity }) => water < 1.5 && `${water} m` },
};

export function alertsFor(readings: readonly Reading[]): Alert[] {
  return readings.flatMap((reading) =>
    Object.entries(RULES).flatMap(([rule, { level, broken }]) => {
      const value = broken(reading);
      return value === false ? [] : [{ rule, level, text: `${reading.place}: ${value}` }];
    }),
  );
}
