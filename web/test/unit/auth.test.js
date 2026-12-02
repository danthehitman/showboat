import assert from "node:assert/strict";
import test from "node:test";
import { initAuth } from "../../js/auth.js";
import { APIError } from "../../js/api.js";

class Element extends EventTarget {
  hidden = false;
  disabled = false;
  open = false;
  value = "";
  textContent = "";
  children = new Map();
  querySelector(selector) {
    if (!this.children.has(selector))
      this.children.set(selector, new Element());
    return this.children.get(selector);
  }
  focus() {
    this.focused = true;
  }
  setAttribute() {}
  close() {
    this.open = false;
    this.dispatchEvent(new Event("close"));
  }
}

function fixture(request) {
  const elements = new Map();
  const get = (id) => {
    if (!elements.has(id)) elements.set(id, new Element());
    return elements.get(id);
  };
  const root = { querySelector: (selector) => get(selector.slice(1)) };
  return { get, ready: initAuth({ root, request }) };
}

async function event(element, name) {
  element.dispatchEvent(new Event(name, { cancelable: true }));
  // Allow async event handlers and their promise continuations to settle.
  await new Promise((resolve) => setImmediate(resolve));
}

test("refresh restores identity without exposing sign-in while checking", async () => {
  let resolve;
  const f = fixture(
    () =>
      new Promise((r) => {
        resolve = r;
      }),
  );
  assert.equal(f.get("sign-in").hidden, true);
  assert.equal(f.get("account-menu").hidden, true);
  resolve({ email: "dan@example.com" });
  await f.ready;
  assert.equal(f.get("sign-in").hidden, true);
  assert.equal(f.get("account-menu").hidden, false);
  assert.equal(f.get("account-email").textContent, "dan@example.com");
});

test("only 401 means signed out; failed checks offer retry", async () => {
  const f = fixture(async () => {
    throw new APIError(503);
  });
  await f.ready;
  assert.equal(f.get("sign-in").hidden, true);
  assert.equal(f.get("session-retry").hidden, false);
  const signedOut = fixture(async () => {
    throw new APIError(401);
  });
  await signedOut.ready;
  assert.equal(signedOut.get("sign-in").hidden, false);
  assert.equal(signedOut.get("session-retry").hidden, true);
});

test("email, OTP, sign-in and logout transition state and clear private fields", async () => {
  let active = false;
  const calls = [];
  const f = fixture(async (path, options) => {
    calls.push([path, options]);
    if (path === "me") {
      if (!active) throw new APIError(401);
      return { email: "dan@example.com" };
    }
    if (path === "session") active = options.method === "POST";
    return {};
  });
  await f.ready;
  f.get("sign-in-panel").open = true;
  f.get("email").value = "dan@example.com";
  await event(f.get("email-form"), "submit");
  assert.equal(f.get("email-form").hidden, true);
  assert.equal(f.get("otp-form").hidden, false);
  assert.equal(f.get("otp-email").textContent, "dan@example.com");
  f.get("otp").value = "123456";
  await event(f.get("otp-form"), "submit");
  assert.equal(f.get("account-menu").hidden, false);
  assert.equal(f.get("sign-in-panel").open, false);
  assert.equal(f.get("otp").value, "");
  assert.equal(f.get("email").value, "");
  await event(f.get("logout"), "click");
  assert.equal(f.get("sign-in").hidden, false);
  assert.equal(f.get("account-menu").hidden, true);
  assert.equal(f.get("account-email").textContent, "");
  assert.deepEqual(
    calls.map(([path, opts]) => `${opts?.method ?? "GET"} ${path}`),
    ["GET me", "POST otp", "POST session", "GET me", "DELETE session"],
  );
});

test("logout failure retains account and warns that the session may remain active", async () => {
  const f = fixture(async (path) => {
    if (path === "me") return { email: "dan@example.com" };
    throw new TypeError("network unavailable");
  });
  await f.ready;
  await event(f.get("logout"), "click");
  assert.equal(f.get("account-menu").hidden, false);
  assert.match(f.get("session-status").textContent, /may still be active/);
  assert.equal(f.get("logout").disabled, false);
});

test("invalid OTP keeps the form available; changing email clears the code", async () => {
  const f = fixture(async (path) => {
    if (path === "otp") return {};
    throw new APIError(401);
  });
  await f.ready;
  f.get("email").value = "dan@example.com";
  await event(f.get("email-form"), "submit");
  f.get("otp").value = "123456";
  await event(f.get("otp-form"), "submit");
  assert.match(f.get("auth-feedback").textContent, /invalid or expired/);
  assert.equal(f.get("otp-form").querySelector("fieldset").disabled, false);
  await event(f.get("change-email"), "click");
  assert.equal(f.get("email-form").hidden, false);
  assert.equal(f.get("otp").value, "");
});
