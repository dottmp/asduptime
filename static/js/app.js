// collapseable rows logic
(() => {
  const STORAGE_KEY = "asduptime:expanded";
  const expanded = new Set();

  try {
    for (const id of JSON.parse(sessionStorage.getItem(STORAGE_KEY) || "[]")) {
      expanded.add(String(id));
    }
  } catch {}

  const idOf = (tbody) => tbody.id.replace("monitor-", "");

  function save() {
    sessionStorage.setItem(STORAGE_KEY, JSON.stringify([...expanded]));
  }

  function apply(tbody, open) {
    const id = idOf(tbody);
    tbody.classList.toggle("is-expanded", open);

    const row = tbody.querySelector(".monitor__row");
    if (row) row.setAttribute("aria-expanded", String(open));

    if (open) expanded.add(id);
    else expanded.delete(id);
  }

  function toggle(tbody) {
    apply(tbody, !tbody.classList.contains("is-expanded"));
    save();
  }

  function restore() {
    const live = new Set();
    let changed = false;

    for (const tbody of document.querySelectorAll("tbody.monitor")) {
      const id = idOf(tbody);
      live.add(id);

      if (expanded.has(id)) apply(tbody, true);
    }

    for (const id of [...expanded]) {
      if (!live.has(id)) {
        expanded.delete(id);
        changed = true;
      }
    }

    if (changed) save();

    // the empty-state row is replaced by the first monitor added
    if (document.querySelector("#monitors tbody.monitor")) {
      document.querySelector("#monitors .monitors__empty")?.remove();
    }
  }

  document.addEventListener("click", (event) => {
    const row = event.target.closest(".monitor__row");
    if (!row || event.target.closest("a, button, input, select, textarea")) {
      return;
    }
    toggle(row.closest("tbody.monitor"));
  });

  document.addEventListener("keydown", (event) => {
    if (event.key !== "Enter" && event.key !== " ") return;

    const row = event.target.closest(".monitor__row");
    if (!row) return;

    event.preventDefault();
    toggle(row.closest("tbody.monitor"));
  });

  document.body.addEventListener("htmx:afterSettle", restore);
  restore();
})();
