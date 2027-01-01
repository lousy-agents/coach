import type { Shift } from "../model/shift.ts";

export async function shifts(rota: string): Promise<Shift[]> {
  const { ROTA_SERVICE, ROTA_TOKEN } = process.env;
  const response = await fetch(`${ROTA_SERVICE}/rotas/${rota}/shifts?page=1`, { headers: { authorization: `Bearer ${ROTA_TOKEN}` } });
  if (!response.ok) throw new Error(`the service answered ${response.status}`);
  return ((await response.json()) as { shifts: Shift[] }).shifts;
}
