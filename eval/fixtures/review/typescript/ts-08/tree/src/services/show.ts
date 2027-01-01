import type { Shift } from "../model/shift.ts";
import { shifts } from "../stores/rotaService.ts";

export const show = (rota: string): Promise<Shift[]> => shifts(rota);
