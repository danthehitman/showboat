import assert from "node:assert/strict";
import test from "node:test";
import { APIError, browserRequest } from "../../js/api.js";

test("browser requests are same-origin, uncached, and never carry bearer tokens", async (t) => {
  const requests = [];
  t.mock.method(globalThis, "fetch", async (url, options) => {
    requests.push({ url, ...options });
    return new Response('{"email":"dan@example.com"}', { status: 200 });
  });
  await browserRequest("me");
  await browserRequest("otp", {
    method: "POST",
    body: { email: "dan@example.com" },
  });
  assert.equal(requests[0].url, "/api/browser/me");
  assert.equal(requests[0].credentials, "same-origin");
  assert.equal(requests[0].cache, "no-store");
  assert.equal(requests[0].redirect, "error");
  assert.deepEqual(requests[0].headers, {});
  assert.equal(requests[1].headers["X-Showboat-Request"], "1");
  assert.equal(requests[1].headers["Content-Type"], "application/json");
  assert.equal(requests[1].headers.Authorization, undefined);
});

test("logout handles an empty response; errors expose status, not server text", async (t) => {
  t.mock.method(
    globalThis,
    "fetch",
    async () => new Response(null, { status: 204 }),
  );
  assert.equal(await browserRequest("session", { method: "DELETE" }), null);
  globalThis.fetch = async () => new Response("raw-secret", { status: 403 });
  await assert.rejects(
    browserRequest("session", { method: "DELETE" }),
    (error) => {
      assert.ok(error instanceof APIError);
      assert.equal(error.status, 403);
      assert.equal(error.message.includes("raw-secret"), false);
      return true;
    },
  );
});
