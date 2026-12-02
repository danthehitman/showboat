import { APIError, browserRequest } from "./api.js";

export function initAuth({ root = document, request = browserRequest } = {}) {
  const get = (id) => root.querySelector(`#${id}`);
  const signIn = get("sign-in");
  const dialog = get("sign-in-panel");
  const menu = get("account-menu");
  const status = get("session-status");
  const retry = get("session-retry");
  const emailForm = get("email-form");
  const otpForm = get("otp-form");
  const email = get("email");
  const otp = get("otp");
  const feedback = get("auth-feedback");
  const logout = get("logout");
  let busy = false;
  let checkGeneration = 0;

  function setBusy(value) {
    busy = value;
    emailForm.querySelector("fieldset").disabled = value;
    otpForm.querySelector("fieldset").disabled = value;
    logout.disabled = value;
    retry.disabled = value;
    dialog.setAttribute("aria-busy", String(value));
  }

  function step(name) {
    emailForm.hidden = name !== "email";
    otpForm.hidden = name !== "otp";
    feedback.textContent = "";
  }

  function clearPrivateState() {
    email.value = "";
    otp.value = "";
    get("otp-email").textContent = "";
    get("account-email").textContent = "";
    menu.open = false;
    step("email");
  }

  function signedOut() {
    clearPrivateState();
    if (dialog.open) dialog.close();
    signIn.hidden = false;
    menu.hidden = true;
    status.textContent = "";
    retry.hidden = true;
  }

  function signedIn(identity) {
    if (typeof identity?.email !== "string")
      throw new Error("Invalid identity response");
    clearPrivateState();
    signIn.hidden = true;
    menu.hidden = false;
    get("account-email").textContent = identity.email;
    status.textContent = "";
    retry.hidden = true;
    if (dialog.open) {
      // panel.js returns focus to its trigger on close; that trigger is now
      // hidden, so focus the account control after the panel's close listener.
      dialog.addEventListener(
        "close",
        () => menu.querySelector("summary").focus(),
        { once: true },
      );
      dialog.close();
    }
  }

  async function checkSession() {
    const generation = ++checkGeneration;
    signIn.hidden = true;
    menu.hidden = true;
    retry.hidden = true;
    status.textContent = "Checking sign-in…";
    setBusy(true);
    try {
      const identity = await request("me");
      if (generation === checkGeneration) signedIn(identity);
    } catch (error) {
      if (generation !== checkGeneration) return;
      if (error instanceof APIError && error.status === 401) {
        signedOut();
      } else {
        status.textContent = "Sign-in unavailable. Please retry.";
        if (dialog.open)
          feedback.textContent =
            "Could not check your session. Close this panel and choose Retry, or refresh.";
        retry.hidden = false;
      }
    } finally {
      if (generation === checkGeneration) setBusy(false);
    }
  }

  emailForm.addEventListener("submit", async (event) => {
    event.preventDefault();
    if (busy) return;
    setBusy(true);
    feedback.textContent = "Requesting a code…";
    try {
      await request("otp", {
        method: "POST",
        body: { email: email.value.trim() },
      });
      step("otp");
      get("otp-email").textContent = email.value.trim();
    } catch (error) {
      feedback.textContent =
        error instanceof APIError && error.status === 429
          ? "Too many requests. Please wait before trying again."
          : "Could not request a code. Please try again.";
    } finally {
      setBusy(false);
      // A disabled field cannot be focused until its fieldset is enabled.
      if (!otpForm.hidden && dialog.open) otp.focus();
    }
  });

  get("change-email").addEventListener("click", () => {
    if (busy) return;
    otp.value = "";
    step("email");
    email.focus();
  });

  otpForm.addEventListener("submit", async (event) => {
    event.preventDefault();
    if (busy) return;
    setBusy(true);
    feedback.textContent = "Signing in…";
    try {
      await request("session", {
        method: "POST",
        body: { email: email.value.trim(), otp: otp.value },
      });
      otp.value = "";
      // The HttpOnly cookie was set by the response, not read by this code.
      await checkSession();
    } catch (error) {
      feedback.textContent =
        error instanceof APIError && error.status === 401
          ? "That code is invalid or expired. Try again or request a new one."
          : "Sign-in could not be confirmed. Retry, or refresh to check your session.";
    } finally {
      setBusy(false);
    }
  });

  logout.addEventListener("click", async () => {
    if (busy) return;
    setBusy(true);
    try {
      await request("session", { method: "DELETE" });
      signedOut();
      signIn.focus();
    } catch (error) {
      if (error instanceof APIError && error.status === 401) {
        signedOut();
        signIn.focus();
      } else {
        status.textContent =
          "Logout failed. Your session may still be active; try again.";
      }
    } finally {
      setBusy(false);
    }
  });

  retry.addEventListener("click", () => {
    if (!busy) void checkSession();
  });
  return checkSession();
}
