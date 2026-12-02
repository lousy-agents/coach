import { prisma } from "./prisma";

export function listDrafts() {
  return prisma.post.findMany({ where: { published: false } });
}
