import {
  el,
  bar,
  group,
  panel,
  field,
  form,
  button,
  api,
  edit,
  remove,
  table,
  pager,
  roles,
  modal,
  facts,
  fmtDate,
} from "./ui.js";
const statuses = { active: "Активен", blocked: "Заблокирован" };

export async function accounts(params, go) {
  const result = await api("/admin/users?" + params);
  const filters = form(
    [
      el(
        "div",
        "grid",
        field("q", "Email", { value: params.get("q") }),
        field("role", "Роль", {
          choices: [["", "Все"], ...Object.entries(roles)],
          value: params.get("role"),
        }),
        field("status", "Статус", {
          choices: [["", "Все"], ...Object.entries(statuses)],
          value: params.get("status"),
        }),
      ),
    ],
    "Найти",
    (v) => go("users?" + new URLSearchParams(v)),
  );
  return [
    bar("Пользователи"),
    panel("Поиск", filters),
    panel(
      "Учётные записи (" + result.total + ")",
      table(
        ["Email", "Роль", "Статус", "Управление"],
        result.items.map((u) => {
          const path = "/admin/users/" + u.id;
          return [
            u.email,
            roles[u.role],
            statuses[u.status],
            group(
              button("Роль", () =>
                edit(
                  "Роль для " + u.email,
                  [
                    field("roleCode", "Роль", {
                      choices: Object.entries(roles),
                      value: u.role,
                    }),
                  ],
                  (v) => api(path + "/role", "PATCH", v),
                ),
              ),
              button("Статус", () =>
                edit(
                  "Доступ для " + u.email,
                  [
                    field("statusCode", "Статус", {
                      choices: Object.entries(statuses),
                      value: u.status,
                    }),
                  ],
                  (v) => api(path + "/status", "PATCH", v),
                ),
              ),
            ),
          ];
        }),
        ["q", "role", "status"].some((key) => params.get(key))
          ? "По заданным условиям ничего не найдено. Измените запрос или снимите фильтры."
          : undefined,
      ),
      pager(result.page, result.pageSize, result.total, (n) => {
        const p = new URLSearchParams(params);
        p.set("page", n);
        go("users?" + p);
      }),
    ),
  ];
}

export async function invitations() {
  const data = await api("/admin/invitations");
  function invite() {
    modal(
      "Новое приглашение",
      form(
        [
          field("employeeId", "ID кадровой карточки", {
            type: "number",
            min: 1,
            required: true,
          }),
          field("email", "Email сотрудника", { type: "email", required: true }),
        ],
        "Создать",
        async (v) => {
          const result = await api("/admin/invitations", "POST", {
            ...v,
            employeeId: Number(v.employeeId),
          });
          modal(
            "Приглашение создано",
            el(
              "p",
              "",
              "Передайте код сотруднику для регистрации. Код действует 24 часа.",
            ),
            field("token", "Код приглашения", {
              readOnly: true,
              value: result.token,
            }),
          );
          window.dispatchEvent(new Event("refresh-page"));
        },
      ),
    );
  }
  return [
    bar("Приглашения", button("Создать приглашение", invite, "primary")),
    panel(
      "Выданные приглашения",
      table(
        ["Email", "ID сотрудника", "Действует до", ""],
        data.map((v) => [
          v.email,
          v.employeeId,
          fmtDate(v.expiresAt),
          button("Отозвать", () =>
            remove("Отозвать приглашение?", () =>
              api("/admin/invitations/" + v.id, "DELETE"),
            ),
          ),
        ]),
      ),
    ),
  ];
}

function formatWait(seconds) {
  const total = Math.round(seconds);
  if (total < 60) return total + " с";
  const minutes = Math.floor(total / 60);
  if (minutes < 60) return minutes + " мин " + (total % 60) + " с";
  return Math.floor(minutes / 60) + " ч " + (minutes % 60) + " мин";
}

export async function adminStats() {
  const s = await api("/admin/statistics/users");
  return [
    bar("Статистика"),
    panel(
      "Учётных записей",
      el("strong", "metric", s.total),
      facts(
        [...Object.entries(statuses), ...Object.entries(roles)].map(
          ([k, v]) => [v, String(s[k] || 0)],
        ),
      ),
    ),
    panel(
      "Ожидание регистрации",
      s.averageRegistrationWaitSeconds == null
        ? el("p", "empty", "Пока нет завершённых регистраций с известным временем ожидания.")
        : el("strong", "metric", formatWait(s.averageRegistrationWaitSeconds)),
      el("p", "", "Среднее время от выдачи приглашения до создания учётной записи. Регистраций в расчёте: " + s.measuredRegistrations + "."),
    ),
  ];
}
