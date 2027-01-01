export interface Sign {
  readonly post: number;
  readonly to: string;
  readonly km: number;
  readonly way: string;
}

const ARROWS: ReadonlyMap<string, string> = new Map([["left", "<"], ["right", ">"], ["ahead", "^"]]);

export const WAYS: readonly string[] = [...ARROWS.keys()];

export function signLine({ to, km, way }: Sign): string {
  return [ARROWS.get(way), to, km, "km"].join(" ");
}

export function byPost(signs: readonly Sign[]): Map<number, Sign[]> {
  const posts = new Map<number, Sign[]>();
  for (const sign of signs) posts.set(sign.post, [...(posts.get(sign.post) ?? []), sign]);
  return posts;
}
