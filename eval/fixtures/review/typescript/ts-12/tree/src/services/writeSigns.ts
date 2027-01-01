import { byPost, type Sign, signLine } from "../model/sign.ts";
import { readSigns, writePost } from "../stores/trail.ts";

export async function writeSigns(path: string, folder: string): Promise<string> {
  const posts = byPost((await readSigns(path)) as Sign[]);
  for (const [post, signs] of posts) await writePost(folder, post, signs.map(signLine));
  return `${posts.size} posts written`;
}
