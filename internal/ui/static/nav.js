// After htmx swaps a page into the main region, moves the keyboard's focus
// there, as a full page load would move it to the top of the page. A page
// that asks for the focus itself, with autofocus, keeps it. A menu that is
// open closes when a link in it is followed: htmx keeps the header, so
// nothing else would close it.
document.addEventListener("htmx:afterSettle", ({ detail }) => {
  const main = document.getElementById("main");
  if (detail.target !== main || main.querySelector("[autofocus]")) {
    return;
  }
  main.focus({ preventScroll: true });
});

document.addEventListener("click", ({ target }) => {
  const menu = target.closest?.(".menu:popover-open");
  if (menu && target.closest("a")) {
    menu.hidePopover();
  }
});
