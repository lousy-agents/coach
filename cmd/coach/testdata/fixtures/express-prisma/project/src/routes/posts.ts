import express from "express";

import { prisma } from "../prisma";

const router = express.Router();

router.get("/:id", async (req, res) => {
  const post = await prisma.post.findUnique({ where: { id: Number(req.params.id) } });
  res.json(post);
});

export default router;
