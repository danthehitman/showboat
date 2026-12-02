import assert from "node:assert/strict";
import test from "node:test";
import { bindPanel } from "../../js/panel.js";

// These test our event wiring, not native browser focus trapping or layout.
function fixture() {
  const trigger = new EventTarget();
  trigger.hidden = true;
  let triggerFocus = 0;
  trigger.focus = (options) => {
    assert.equal(options.preventScroll, true);
    triggerFocus++;
  };

  const dialog = new EventTarget();
  dialog.open = false;
  let modalCalls = 0;
  dialog.showModal = () => {
    dialog.open = true;
    modalCalls++;
  };
  dialog.close = () => {
    dialog.open = false;
    dialog.dispatchEvent(new Event("close"));
  };

  let headingFocus = 0;
  const heading = { focus: () => headingFocus++ };
  const closeButton = new EventTarget();
  bindPanel({ trigger, dialog, heading, closeButton });

  return {
    trigger,
    dialog,
    closeButton,
    counts: () => ({ modalCalls, headingFocus, triggerFocus }),
  };
}

const click = (element) => element.dispatchEvent(new Event("click"));

test("binding reveals the trigger without opening the panel", () => {
  const f = fixture();
  assert.equal(f.trigger.hidden, false);
  assert.equal(f.dialog.open, false);
  assert.deepEqual(f.counts(), {
    modalCalls: 0,
    headingFocus: 0,
    triggerFocus: 0,
  });
});

test("opening uses a modal and moves focus to its heading", () => {
  const f = fixture();
  click(f.trigger);
  assert.equal(f.dialog.open, true);
  assert.deepEqual(f.counts(), {
    modalCalls: 1,
    headingFocus: 1,
    triggerFocus: 0,
  });
  click(f.trigger);
  assert.equal(f.counts().modalCalls, 1);
});

test("closing returns focus; reopening does not reset feature content", () => {
  const f = fixture();
  const draft = { text: "an unfinished idea" };
  f.dialog.featureContent = draft;
  click(f.trigger);
  click(f.closeButton);
  assert.equal(f.dialog.open, false);
  assert.equal(f.counts().triggerFocus, 1);
  click(f.trigger);
  assert.equal(f.dialog.featureContent, draft);
  assert.deepEqual(f.counts(), {
    modalCalls: 2,
    headingFocus: 2,
    triggerFocus: 1,
  });
});

test("native close events also return focus, such as Escape dismissal", () => {
  const f = fixture();
  click(f.trigger);
  f.dialog.close();
  assert.equal(f.counts().triggerFocus, 1);
});
