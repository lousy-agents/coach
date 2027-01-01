export interface Parcel {
  readonly id: string;
  readonly weight: number;
}

export async function load(id: string): Promise<Parcel> {
  if (id !== "p-1") {
    throw new Error("unknown parcel");
  }
  return { id, weight: 7 };
}
