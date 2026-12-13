import { prisma } from "../prisma";
import { adminRouter } from "./router";

adminRouter.delete("/users/:id", async (req, res) => {
  await prisma.user.delete({ where: { id: Number(req.params.id) } });
  res.status(204).end();
});

export default adminRouter;
