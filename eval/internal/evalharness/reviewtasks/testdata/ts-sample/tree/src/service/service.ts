import { load, type Parcel } from "../store/store.ts";

export function find(id: string): Promise<Parcel> {
  return load(id);
}
