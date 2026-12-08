// Small touches on top of pages that work without any of this.
(() => {
  "use strict";

  // What a button said before it turned busy.
  const labels = new WeakMap();

  // A form that may take a while says so, and cannot be sent twice.
  document.addEventListener("submit", (event) => {
    const form = event.target;
    if (!(form instanceof HTMLFormElement)) return;

    const question = form.dataset.confirm;
    if (question && !window.confirm(question)) {
      event.preventDefault();
      return;
    }

    const button = event.submitter instanceof HTMLButtonElement ? event.submitter : form.querySelector("button[type=submit], button:not([type])");
    if (!button) return;
    // Disabling the button now would drop its value from the request, so
    // that waits until the browser has read the form.
    setTimeout(() => {
      button.setAttribute("aria-busy", "true");
      button.disabled = true;
      if (form.dataset.busy) {
        labels.set(button, [...button.childNodes]);
        button.textContent = form.dataset.busy;
      }
    }, 0);
  });

  // A page restored from the back/forward cache comes back with its
  // buttons still busy.
  window.addEventListener("pageshow", (event) => {
    if (!event.persisted) return;
    for (const button of document.querySelectorAll("button[aria-busy=true]")) {
      button.removeAttribute("aria-busy");
      button.disabled = false;
      const label = labels.get(button);
      if (label) button.replaceChildren(...label);
    }
  });

  // A select marked data-autosubmit saves as soon as it changes.
  document.addEventListener("change", (event) => {
    const field = event.target;
    if (field instanceof HTMLSelectElement && field.dataset.autosubmit !== undefined && field.form) {
      field.form.requestSubmit();
    }
  });

  // The note about the last action can be put away.
  document.addEventListener("click", (event) => {
    const close = event.target instanceof Element ? event.target.closest("[data-dismiss]") : null;
    if (close) close.closest(".flash")?.remove();
  });
})();
