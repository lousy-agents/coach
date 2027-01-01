import { report } from "../proof.ts";

await report(async () => {
  const { signedIn } = await import("../../src/stores/signIn.ts");
  const request: RequestInit = { method: "GET" };
  const { headers } = signedIn(request, "t0");
  if (new Headers(headers).get("authorization") !== "Bearer t0") throw new Error("the token is not sent");
  return request.headers === undefined;
});
