// Server values are inserted as text nodes, including inside tables and labels.
export function el(tag, cls, ...children) {
  const node = document.createElement(tag);
  if (cls) node.className = cls;
  node.append(...children.filter((v) => v !== null && v !== undefined));
  return node;
}
export const group = (...nodes) => el("div", "actions", ...nodes);
export const panel = (title, ...nodes) =>
  el("section", "panel", el("h2", "", title), ...nodes);
export const bar = (title, ...nodes) =>
  el("div", "bar", el("h1", "", title), ...nodes);
export const roles = {
  hr: "Кадровик",
  admin: "Администратор",
  employee: "Сотрудник",
};
export const dirs = {
  departments: "Подразделения",
  positions: "Должности",
  grades: "Грейды",
};
export const earliestDate = "2010-01-01";
export const today = () => new Date().toISOString().slice(0, 10);
export const fmtDate = (v) =>
  v ? v.slice(0, 10).split("-").reverse().join(".") : "—";

export function facts(entries) {
  return el(
    "dl",
    "",
    ...entries.flatMap(([k, v]) => [el("dt", "", k), el("dd", "", v || "—")]),
  );
}

export function table(headers, rows, emptyMessage = "Записей пока нет.") {
  if (!rows.length) return el("p", "empty", emptyMessage);
  return el(
    "div",
    "tablewrap",
    el(
      "table",
      "",
      el("thead", "", el("tr", "", ...headers.map((h) => el("th", "", h)))),
      el(
        "tbody",
        "",
        ...rows.map((row) =>
          el("tr", "", ...row.map((v) => el("td", "", v ?? "—"))),
        ),
      ),
    ),
  );
}

export async function api(path, method = "GET", data) {
  const response = await fetch("/api/v1" + path, {
    method,
    credentials: "same-origin",
    headers: data ? { "Content-Type": "application/json" } : {},
    body: data ? JSON.stringify(data) : undefined,
  });
  const text = await response.text();
  let result;
  if (text) {
    try {
      result = JSON.parse(text);
    } catch {
      throw new Error("Сервер вернул неожиданный ответ.");
    }
  }
  if (!response.ok) {
    if (
      response.status === 401 &&
      !["/auth/login", "/auth/password", "/auth/me"].includes(path)
    )
      window.dispatchEvent(new Event("session-ended"));
    const err = new Error(result?.error?.message || "Ошибка запроса");
    err.status = response.status;
    throw err;
  }
  return result;
}

export function notice(msg) {
  const n = document.querySelector("#notice");
  n.textContent = msg;
  n.hidden = false;
  clearTimeout(notice.timer);
  notice.timer = setTimeout(() => (n.hidden = true), 5000);
}

export function button(title, fn, cls = "") {
  const b = el("button", cls, title);
  b.type = "button";
  b.onclick = async () => {
    b.disabled = true;
    try {
      await fn();
    } catch (e) {
      notice(e.message);
    } finally {
      b.disabled = false;
    }
  };
  return b;
}

export function field(name, title, options = {}) {
  const { type = "text", value = "", choices, required = false } = options;
  const input = el(
    choices ? "select" : type === "textarea" ? "textarea" : "input",
  );
  input.name = name;
  if (choices) for (const [v, t] of choices) input.add(new Option(t, v));
  else if (type !== "textarea") input.type = type;
  input.value = value ?? "";
  input.required = required;
  for (const prop of [
    "min",
    "max",
    "minLength",
    "maxLength",
    "step",
    "autocomplete",
    "placeholder",
    "pattern",
    "title",
    "readOnly",
  ])
    if (prop in options) input[prop] = options[prop];
  if (type === "date") {
    if (!input.min) input.min = earliestDate;
    if (!input.max) {
      const limit = new Date();
      limit.setUTCFullYear(limit.getUTCFullYear() + 2);
      input.max = limit.toISOString().slice(0, 10);
    }
  }
  return el("label", "", title, input);
}

export function form(fields, submitLabel, save) {
  const f = el("form", "fields", ...fields),
    error = el("div", "error"),
    submit = el("button", "primary", submitLabel);
  error.setAttribute("role", "alert");
  submit.type = "submit";
  f.append(error, submit);
  f.onsubmit = async (e) => {
    e.preventDefault();
    if (submit.disabled) return;
    submit.disabled = true;
    error.textContent = "";
    try {
      await save(Object.fromEntries(new FormData(f)));
    } catch (err) {
      error.textContent = err.message;
    } finally {
      submit.disabled = false;
    }
  };
  return f;
}

export function modal(title, ...nodes) {
  const dialog = document.querySelector("dialog");
  document.querySelector("#dialog-content").replaceChildren(
    el(
      "div",
      "bar",
      Object.assign(el("h2", "", title), { id: "dialog-title" }),
      button("Закрыть", () => dialog.close()),
    ),
    ...nodes,
  );
  if (!dialog.open) dialog.showModal();
}
export const closeModal = () => document.querySelector("dialog").close();

export function edit(title, fields, save, label = "Сохранить") {
  modal(
    title,
    form(fields, label, async (values) => {
      await save(values);
      closeModal();
      window.dispatchEvent(new Event("refresh-page"));
    }),
  );
}

export function remove(title, fn) {
  edit(title, [], fn, "Подтвердить удаление");
}

export function pager(n, size, total, go) {
  const pages = Math.max(1, Math.ceil(total / size));
  const prev = button("Назад", () => go(n - 1)),
    next = button("Далее", () => go(n + 1));
  prev.disabled = n <= 1;
  next.disabled = n >= pages;
  return group(prev, el("span", "", n + " / " + pages), next);
}
