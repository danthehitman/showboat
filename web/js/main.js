import { bindPanel } from "./panel.js";
import { initAuth } from "./auth.js";

const dialog = document.querySelector("#sign-in-panel");

if (typeof dialog.showModal === "function") {
  bindPanel({
    trigger: document.querySelector("#sign-in"),
    dialog,
    heading: document.querySelector("#panel-title"),
    closeButton: dialog.querySelector("[data-close-panel]"),
  });
  void initAuth();
} else {
  document.querySelector("#session-status").textContent =
    "Sign-in requires a browser with dialog support.";
}
