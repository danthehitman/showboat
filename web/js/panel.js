// Keep panel mechanics separate from its future sign-in/Shipshape contents.
// Native showModal supplies the top layer, background inertness and Escape.
export function bindPanel({ trigger, dialog, heading, closeButton }) {
  trigger.addEventListener("click", () => {
    if (dialog.open) return;
    dialog.showModal();
    heading.focus();
  });

  closeButton.addEventListener("click", () => dialog.close());

  dialog.addEventListener("close", () => {
    // Do not reset or replace feature content when closing a panel.
    trigger.focus({ preventScroll: true });
  });

  // Reveal only after behavior is ready; do not leave a dead sign-in control
  // when JavaScript is disabled or the browser lacks native dialog support.
  trigger.hidden = false;
}
