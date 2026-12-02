import { prisma } from "../prisma";

export function listUsers() {
  return prisma.user.findMany();
}
