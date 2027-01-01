export interface Finding {
  readonly file: string;
  readonly rule: string;
  readonly text: string;
}

export const summary = (records: number, findings: number): string =>
  `${records} ${records === 1 ? "record" : "records"}, ${findings} ${findings === 1 ? "finding" : "findings"}`;
