// Applies the appearance (light, dark, or the system's) and the theme a
// person chose, and remembers both in localStorage: there are no accounts
// to keep them on. Loaded in <head> as a classic script, not a module: a
// module runs after the page is parsed, and the page would paint once in
// the wrong colors.
{
  const root = document.documentElement;

  const read = (key) => {
    try {
      return localStorage.getItem(key);
    } catch {
      // Private browsing: follow the system and the default theme.
      return null;
    }
  };

  const write = (key, value) => {
    try {
      localStorage.setItem(key, value);
    } catch {
      // The choice lasts for this page only.
    }
  };

  // A name is letters and hyphens, so a stored value can never be more
  // than a name.
  const named = (value) => (/^[a-z-]+$/.test(value ?? "") ? value : "");

  const applyScheme = (value) => {
    if (value === "light" || value === "dark") {
      root.dataset.scheme = value;
    } else {
      delete root.dataset.scheme;
    }
  };

  const applyTheme = (value) => {
    if (named(value)) {
      root.dataset.theme = value;
    } else {
      delete root.dataset.theme;
    }
  };

  applyScheme(read("yoneda-scheme"));
  applyTheme(read("yoneda-theme"));

  document.addEventListener("DOMContentLoaded", () => {
    const scheme = document.getElementById("scheme");
    const theme = document.getElementById("theme");
    if (!scheme || !theme) {
      return;
    }
    scheme.value = root.dataset.scheme ?? "system";
    // A stored theme this build does not have is forgotten.
    theme.value = root.dataset.theme ?? "";
    if (theme.value !== (root.dataset.theme ?? "")) {
      applyTheme("");
      theme.value = "";
    }
    for (const menu of [scheme, theme]) {
      menu.closest(".field").hidden = false;
    }
    scheme.addEventListener("change", () => {
      applyScheme(scheme.value);
      write("yoneda-scheme", scheme.value);
    });
    theme.addEventListener("change", () => {
      applyTheme(theme.value);
      write("yoneda-theme", theme.value);
    });
  });
}
