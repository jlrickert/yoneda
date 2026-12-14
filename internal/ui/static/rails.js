// On a narrow screen, turns the two rails into drawers. Without this file
// the rails follow the page and the header's toggles are links to them, so
// nothing depends on it.
//
// A rail is also a sidebar on a wide screen, so it cannot be a <dialog>:
// it is a manual popover with the dialog role only while it is a drawer,
// and what a modal dialog does by itself is done here: the page behind is
// inert, Escape and a press outside close it, and the focus goes back to
// the toggle.
const narrow = matchMedia("(max-width: 48rem)");
const rails = () => document.querySelectorAll("[data-drawer]");
const toggleOf = (rail) => document.querySelector(`[data-drawer-toggle="${rail.id}"]`);
const isOpen = (rail) => rail.matches(":popover-open");

const close = (rail, { refocus = true } = {}) => {
  if (!isOpen(rail)) {
    return;
  }
  rail.hidePopover();
  rail.removeAttribute("aria-modal");
  document.getElementById("main").inert = false;
  const toggle = toggleOf(rail);
  toggle?.setAttribute("aria-expanded", "false");
  if (refocus) {
    toggle?.focus();
  }
};

const open = (rail) => {
  for (const other of rails()) {
    close(other, { refocus: false });
  }
  rail.showPopover();
  rail.setAttribute("aria-modal", "true");
  document.getElementById("main").inert = true;
  toggleOf(rail)?.setAttribute("aria-expanded", "true");
  (rail.querySelector("a, button") ?? rail).focus();
};

// arm makes the rails drawers while the screen is narrow, and sidebars
// again when it is not.
const arm = () => {
  for (const rail of rails()) {
    const toggle = toggleOf(rail);
    if (narrow.matches) {
      rail.popover = "manual";
      rail.setAttribute("role", "dialog");
      rail.tabIndex = -1;
      toggle?.setAttribute("role", "button");
      toggle?.setAttribute("aria-expanded", String(isOpen(rail)));
    } else {
      close(rail, { refocus: false });
      rail.removeAttribute("popover");
      rail.removeAttribute("role");
      rail.removeAttribute("tabindex");
      toggle?.removeAttribute("role");
      toggle?.removeAttribute("aria-expanded");
    }
  }
};

arm();
narrow.addEventListener("change", arm);

document.addEventListener("click", (event) => {
  const toggle = event.target.closest?.("[data-drawer-toggle]");
  if (toggle) {
    const rail = document.getElementById(toggle.dataset.drawerToggle);
    if (!rail?.hasAttribute("popover")) {
      return; // A wide screen: the link goes to the rail.
    }
    event.preventDefault();
    if (isOpen(rail)) {
      close(rail);
    } else {
      open(rail);
    }
    return;
  }
  for (const rail of rails()) {
    if (!isOpen(rail)) {
      continue;
    }
    // Any pick in a drawer closes it, and so does a press outside it. A
    // press on the dimmed page lands on the rail itself, outside its box.
    const box = rail.getBoundingClientRect();
    const inside =
      event.clientX >= box.left && event.clientX <= box.right && event.clientY >= box.top && event.clientY <= box.bottom;
    const picked = rail.contains(event.target) ? event.target.closest("a, button") : null;
    if (picked?.matches(".rail-close")) {
      event.preventDefault();
      close(rail);
    } else if (picked) {
      close(rail, { refocus: false });
    } else if (!rail.contains(event.target) || !inside) {
      close(rail);
    }
  }
});

document.addEventListener("keydown", (event) => {
  if (event.key !== "Escape") {
    return;
  }
  for (const rail of rails()) {
    close(rail);
  }
});

// Space presses a button; the toggles are links made buttons.
document.addEventListener("keydown", (event) => {
  if (event.key === " " && event.target.matches?.('[data-drawer-toggle][role="button"]')) {
    event.preventDefault();
    event.target.click();
  }
});
