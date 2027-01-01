import express from "express";

import { listDrafts } from "./drafts";
import { requireAuth } from "./middleware/auth";
import { prisma } from "./prisma";
import adminRouter from "./routes/admin";
import postsRouter from "./routes/posts";
import { listUsers } from "./services/users";

const app = express();
app.use(express.json());

app.get("/users", async (req, res) => {
  const users = await prisma.user.findMany();
  res.json(users);
});

app.get("/feed", requireAuth, async (req, res) => {
  const posts = await prisma.post.findMany({ where: { published: true } });
  res.json(posts);
});

app.get("/drafts", async (req, res) => {
  res.json(await listDrafts());
});

app.get("/people", async (req, res) => {
  res.json(await listUsers());
});

app.use("/posts", postsRouter);
app.use("/admin", adminRouter);

app.listen(3000);
