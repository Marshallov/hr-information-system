import {
  el,
  bar,
  panel,
  field,
  form,
  button,
  api,
  edit,
  roles,
  notice,
  facts,
} from "./ui.js";
import { employees, card, directories, headcount } from "./hr.js";
import { accounts, invitations, adminStats } from "./admin.js";

const main = document.querySelector("main");
const nav = document.querySelector("nav");
const identity = document.querySelector("#identity");

let user = null;
let version = 0;

const go = (route) => {
  if (location.hash.slice(1) === route) render();
  else location.hash = route;
};

function home() {
  if (user.role === "hr") return "employees";
  if (user.role === "admin") return "users";
  return user.employeeId ? "card/" + user.employeeId : "account";
}

function signOut() {
  user = null;
  version++;
  document.querySelector("dialog").close();
  history.replaceState(null, "", location.pathname);
  login();
}

function login(register = false) {
  main.dataset.screen = "login";
  nav.hidden = true;
  nav.replaceChildren();
  identity.textContent = "Отдел кадров";
  document.title = "Вход · Кадры";
  const fields = [
    register
      ? field("token", "Код приглашения", { required: true })
      : field("email", "Электронная почта", {
          type: "email",
          required: true,
          autocomplete: "username",
        }),
    field("password", "Пароль", {
      type: "password",
      required: true,
      minLength: register ? 10 : 1,
      autocomplete: register ? "new-password" : "current-password",
    }),
  ];
  const auth = form(
    fields,
    register ? "Создать аккаунт" : "Войти",
    async (values) => {
      if (register) {
        await api("/auth/register", "POST", values);
        login();
        notice("Аккаунт создан. Войдите со своим email.");
      } else {
        user = await api("/auth/login", "POST", values);
        go(home());
      }
    },
  );
  main.replaceChildren(
    el(
      "div",
      "login",
      el(
        "div",
        "cover",
        el("h1", "", el("span", "", "Отдел "), el("span", "", "кадров")),
      ),
      el(
        "section",
        "entry",
        el("h2", "", register ? "Регистрация" : "Вход в систему"),
        auth,
        button(
          register ? "Вернуться ко входу" : "Регистрация по приглашению",
          () => login(!register),
          "textbtn",
        ),
      ),
    ),
  );
}

async function render() {
  if (!user) return login();
  const revision = ++version;
  const [route, query = ""] = (location.hash.slice(1) || home()).split("?"),
    params = new URLSearchParams(query);
  const links =
    user.role === "hr"
      ? [
          ["employees", "Сотрудники"],
          ["dirs", "Справочники"],
          ["stats", "Численность"],
        ]
      : user.role === "admin"
        ? [
            ["users", "Пользователи"],
            ["invites", "Приглашения"],
            ["stats", "Статистика"],
          ]
        : [];
  if (user.employeeId) links.push(["card/" + user.employeeId, "Моя карточка"]);
  links.push(["account", "Мой аккаунт"], ["about", "Об авторе"]);
  main.dataset.screen = route.split("/")[0];
  nav.hidden = false;
  identity.replaceChildren(
    el("span", "role", roles[user.role]),
    el("span", "email", user.email),
  );
  nav.replaceChildren(
    ...links.map(([key, title]) => {
      const b = button(title, () => go(key));
      if (
        key === route ||
        (key === "employees" &&
          route.startsWith("card/") &&
          route !== "card/" + user.employeeId)
      )
        b.setAttribute("aria-current", "page");
      return b;
    }),
    button("Выйти", async () => {
      await api("/auth/logout", "POST");
      signOut();
    }),
  );
  main.replaceChildren(el("p", "loading", "Загрузка…"));
  let nodes;
  try {
    if (route === "employees" && user.role === "hr")
      nodes = await employees(params, go);
    else if (/^card\/\d+$/.test(route))
      nodes = await card(route.split("/")[1], user, go);
    else if (route === "dirs" && user.role === "hr")
      nodes = await directories();
    else if (route === "stats" && user.role === "hr")
      nodes = await headcount(params, go);
    else if (route === "stats" && user.role === "admin")
      nodes = await adminStats();
    else if (route === "users" && user.role === "admin")
      nodes = await accounts(params, go);
    else if (route === "invites" && user.role === "admin")
      nodes = await invitations();
    else if (route === "account")
      nodes = [
        bar("Мой аккаунт"),
        panel(
          user.email,
          facts([["Роль", roles[user.role]]]),
          button("Сменить пароль", () =>
            edit(
              "Смена пароля",
              [
                field("currentPassword", "Текущий пароль", {
                  type: "password",
                  required: true,
                  autocomplete: "current-password",
                }),
                field("newPassword", "Новый пароль", {
                  type: "password",
                  required: true,
                  minLength: 10,
                  autocomplete: "new-password",
                }),
              ],
              async (v) => {
                await api("/auth/password", "PUT", v);
                signOut();
                notice("Пароль изменён. Войдите снова.");
              },
            ),
          ),
        ),
      ];
    else if (route === "about") {
      const a = await api("/about");
      nodes = [
        bar("Об авторе"),
        panel(
          a.fullName || "Автор проекта",
          facts([
            ["Группа", a.group],
            ["Учебное заведение", a.institution],
            ["Контакт", a.contact],
            ["Опыт", a.experience],
            ["Начало работы", a.startDate],
            ["Завершение", a.endDate],
          ]),
        ),
      ];
    } else
      nodes = [
        bar("Страница недоступна"),
        button("На главную", () => go(home())),
      ];
  } catch (e) {
    nodes = [
      bar("Не удалось открыть страницу"),
      el("p", "error", e.message),
      button("Повторить", render),
    ];
  }
  if (revision === version) {
    main.replaceChildren(...nodes);
    document.title =
      (main.querySelector("h1")?.textContent || "Отдел кадров") + " · Кадры";
  }
}
window.addEventListener("hashchange", () => {
  document.querySelector("dialog").close();
  render();
});
window.addEventListener("refresh-page", render);
window.addEventListener("session-ended", () => {
  signOut();
  notice("Сессия завершена. Войдите снова.");
});

async function start() {
  try {
    user = await api("/auth/me");
    await render();
  } catch (e) {
    if (e.status === 401) login();
    else
      main.replaceChildren(
        bar("Сервис недоступен"),
        el("p", "error", e.message),
        button("Повторить", start),
      );
  }
}
start();
