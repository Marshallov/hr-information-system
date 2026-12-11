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
  facts,
  dirs,
  today,
  fmtDate,
} from "./ui.js";
const fullName = (c) =>
  [c.lastName, c.firstName, c.middleName].filter(Boolean).join(" ");
const dirKeys = Object.keys(dirs);
const directory = (key) => api("/directories/" + key);
const dirOptions = (items) => items.map((v) => [v.code, v.name]);

async function dictionaries() {
  return Object.fromEntries(
    await Promise.all(dirKeys.map(async (k) => [k, await directory(k)])),
  );
}
const departmentName = (items, code) =>
  items.find((v) => v.code === code)?.name ?? code ?? "—";

function shiftYears(iso, years) {
  const date = new Date(iso);
  const year = date.getUTCFullYear() + years;
  const month = date.getUTCMonth();
  const last = new Date(Date.UTC(year, month + 1, 0)).getUTCDate();
  return new Date(Date.UTC(year, month, Math.min(last, date.getUTCDate())));
}

function cardFields(c = {}, personal = false) {
  const day = today();
  const oldest = shiftYears(day, -101);
  oldest.setUTCDate(oldest.getUTCDate() + 1);
  const bounds = {
    min: oldest.toISOString().slice(0, 10),
    max: shiftYears(day, -16).toISOString().slice(0, 10),
  };
  const historicalBirthDate = c.birthDate && (c.birthDate < bounds.min || c.birthDate > bounds.max);
  const general = [
    field("lastName", "Фамилия", { value: c.lastName, required: true }),
    field("firstName", "Имя", { value: c.firstName, required: true }),
    field("middleName", "Отчество", { value: c.middleName }),
    field("birthDate", historicalBirthDate ? `Дата рождения (сейчас ${fmtDate(c.birthDate)})` : "Дата рождения", {
      type: "date",
      value: historicalBirthDate ? "" : c.birthDate,
      ...bounds,
    }),
    field("sex", "Пол", {
      choices: [["Мужской", "Мужской"], ["Женский", "Женский"]],
      value: ["Мужской", "Женский"].find((v) => v.toLowerCase() === c.sex?.trim().toLowerCase()) ?? "",
    }),
  ];
  return [
    ...(personal ? [] : general),
    field("phone", "Телефон", {
      type: "tel",
      value: c.phone,
      autocomplete: "tel",
      placeholder: "+7 (912) 345-67-89",
      title: "Введите российский номер с +7 или 8, например +7 (912) 345-67-89.",
      pattern: String.raw`(\+7|8)[ \-]?(\([2-589][0-9]{2}\)|[2-589][0-9]{2})[ \-]?[0-9]{3}[ \-]?[0-9]{2}[ \-]?[0-9]{2}`,
    }),
    field("about", "О сотруднике", { type: "textarea", value: c.about }),
  ];
}

function cleanedCard(v) {
  if (!v.birthDate) delete v.birthDate;
  return v;
}

export async function employees(params, go) {
  const [result, dict] = await Promise.all([
    api("/employees?" + params),
    dictionaries(),
  ]);
  function set(values) {
    const q = new URLSearchParams();
    for (const [k, v] of Object.entries(values)) if (v) q.set(k, v);
    go("employees?" + q);
  }
  const search = field("q", "Поиск по ФИО", {
    type: "search",
    value: params.get("q"),
  });
  const filters = [];
  for (const [i, key] of dirKeys.entries()) {
    const name = ["department_code", "position_code", "grade_code"][i];
    filters.push(
      field(name, dirs[key], {
        choices: [["", "Все"], ...dirOptions(dict[key])],
        value: params.get(name),
      }),
    );
  }
  filters.push(
    field("employment_status", "Кадровый статус", {
      choices: [
        ["", "Все"],
        ["active", "Работает"],
        ["former", "Уволен"],
        ["unassigned", "Без назначений"],
      ],
      value: params.get("employment_status"),
    }),
    field("sort", "Сортировать по", {
      choices: [
        ["last_name", "Фамилии"],
        ["department", "Отделу"],
        ["position", "Должности"],
        ["assignment_start", "Дате назначения"],
      ],
      value: params.get("sort") || "last_name",
    }),
    field("order", "Порядок", {
      choices: [
        ["asc", "По возрастанию"],
        ["desc", "По убыванию"],
      ],
      value: params.get("order") || "asc",
    }),
  );
  const details = el(
    "details",
    "filter-options",
    el("summary", "", "Фильтры и сортировка"),
    el("div", "grid", ...filters),
  );
  details.open = [...params.keys()].some((k) => k !== "page" && k !== "q");
  return [
    bar(
      "Сотрудники",
      button(
        "Добавить сотрудника",
        () =>
          edit("Новый сотрудник", cardFields(), (v) =>
            api("/employees", "POST", cleanedCard(v)),
          ),
        "primary",
      ),
    ),
    form([search, details], "Применить", set),
    panel(
      "Реестр (" + result.total + ")",
      table(
        ["ФИО", "Отдел", "Должность", "ID"],
        result.items.map((c) => [
          button(fullName(c), () => go("card/" + c.id), "textbtn"),
          departmentName(dict.departments, c.currentAssignment?.departmentCode),
          departmentName(dict.positions, c.currentAssignment?.positionCode),
          c.id,
        ]),
        ["q", "department_code", "position_code", "grade_code", "employment_status"].some((key) => params.get(key))
          ? "По заданным условиям ничего не найдено. Измените запрос или снимите фильтры."
          : undefined,
      ),
      pager(result.page, result.pageSize, result.total, (n) =>
        set({ ...Object.fromEntries(params), page: n }),
      ),
    ),
  ];
}
const docNames = {
  passport: "Паспорт",
  snils: "СНИЛС",
  "medical-policy": "Полис ОМС",
};

async function openDocument(path, kind, hr, birthDate) {
  const url = path + "/documents/" + kind;
  let doc;
  try {
    doc = await api(url);
  } catch (e) {
    if (e.status !== 404) throw e;
  }
  const fields = [
    field("number", "Номер", { required: true, value: doc?.number }),
  ];
  if (kind === "passport")
    fields.push(
      field("series", "Серия", { required: true, value: doc?.series }),
      field("issuedBy", "Кем выдан", { required: true, value: doc?.issuedBy }),
    );
  if (!birthDate) fields.push(el("p", "", "Чтобы указать дату выдачи, сначала заполните дату рождения в карточке."));
  if (birthDate) fields.push(
    field("issuedOn", "Дата выдачи", {
      type: "date",
      min: birthDate && kind === "passport" ? shiftYears(birthDate, 14).toISOString().slice(0, 10) : birthDate,
      max: today(),
      required: kind === "passport",
      value: doc?.issuedOn,
    }),
  );
  const nodes = [
    doc
      ? facts([
          ["Номер", doc.number],
          ...(kind === "passport"
            ? [
                ["Серия", doc.series],
                ["Кем выдан", doc.issuedBy],
              ]
            : []),
          ["Дата выдачи", fmtDate(doc.issuedOn)],
        ])
      : el("p", "", "Документ не заполнен."),
  ];
  if (hr)
    nodes.push(
      group(
        button(doc ? "Редактировать" : "Добавить", () =>
          edit(docNames[kind], fields, (v) => {
            if (!birthDate && kind === "passport") throw new Error("Для паспорта заполните дату рождения в карточке.");
            if (!v.issuedOn) delete v.issuedOn;
            return api(url, "PUT", v);
          }),
        ),
        doc
          ? button(
              "Удалить",
              () => remove("Удалить документ?", () => api(url, "DELETE")),
              "danger",
            )
          : null,
      ),
    );
  modal(docNames[kind], ...nodes);
}
import { modal } from "./ui.js";

export async function card(id, user, go) {
  const path = "/employees/" + id;
  const [c, history, dict] = await Promise.all([
    api(path),
    api(path + "/assignments"),
    dictionaries(),
  ]);
  const hr = user.role === "hr";
  const active = c.currentAssignment;
  function assignment() {
    const dateKey = active ? "effectiveDate" : "startDate";
    const fields = dirKeys.map((key, i) => {
      const name = ["departmentCode", "positionCode", "gradeCode"][i];
      return field(name, dirs[key], {
        choices: [["", "Выберите значение"], ...dirOptions(dict[key])],
        required: true,
        value: active?.[name],
      });
    });
    fields.push(
      field("salary", "Оклад, ₽", {
        type: "number",
        min: 0,
        step: ".01",
        required: true,
        value: active?.salary,
      }),
      field(dateKey, "Дата начала", {
        type: "date",
        required: true,
        max: today(),
        value: today(),
      }),
    );
    edit(active ? "Перевод сотрудника" : "Назначение сотрудника", fields, (v) =>
      api(
        path + (active ? "/transfers" : "/assignments"),
        "POST",
        active ? { ...v, previousAssignmentId: active.id } : v,
      ),
    );
  }
  const actions = group(
    button("Редактировать", () =>
      edit("Карточка сотрудника", cardFields(c, !hr), (v) =>
        api(path, "PATCH", cleanedCard(v)),
      ),
    ),
  );
  if (hr)
    actions.append(
      button(
        "Удалить карточку",
        () =>
          remove("Удалить карточку " + fullName(c) + "?", async () => {
            await api(path, "DELETE");
            go("employees");
          }),
        "danger",
      ),
    );
  const jobs = panel(
    "Кадровая история",
    table(
      ["Период", "Подразделение", "Должность", "Грейд", "Оклад, ₽"],
      history.map((h) => [
        fmtDate(h.startDate) +
          " — " +
          (h.endDate ? fmtDate(h.endDate) + " (искл.)" : "по настоящее время"),
        departmentName(dict.departments, h.departmentCode),
        departmentName(dict.positions, h.positionCode),
        departmentName(dict.grades, h.gradeCode),
        Number(h.salary).toLocaleString("ru-RU"),
      ]),
    ),
  );
  function offsetDay(day, days) {
    const date = new Date(day);
    date.setUTCDate(date.getUTCDate() + days);
    return date.toISOString().slice(0, 10);
  }

  function terminate() {
    const filedOn = today();
    edit(
      "Увольнение",
      [
        el("p", "", "Дата оформления увольнения — " + fmtDate(filedOn)),
        field("lastWorkingDay", "Последний рабочий день", {
          type: "date",
          min: filedOn,
          max: offsetDay(filedOn, 14),
          value: filedOn,
          required: true,
        }),
      ],
      (v) => api(path + "/termination", "POST", { ...v, assignmentId: active.id }),
    );
  }

  if (hr) {
    if (active?.endDate) {
      jobs.append(el("p", "", "Последний рабочий день — " + fmtDate(offsetDay(active.endDate, -1))));
    } else {
      jobs.append(group(
        button(active ? "Перевести" : "Оформить назначение", assignment),
        active ? button("Оформить увольнение", terminate) : null,
      ));
    }
  }
  return [
    bar(fullName(c)),
    panel(
      "Карточка № " + c.id,
      facts([
        ["Дата рождения", fmtDate(c.birthDate)],
        ["Пол", c.sex],
        ["Телефон", c.phone],
        ["О сотруднике", c.about],
      ]),
      actions,
    ),
    jobs,
    panel(
      "Документы",
      group(
        ...Object.entries(docNames).map(([k, n]) =>
          button(n, () => openDocument(path, k, hr, c.birthDate)),
        ),
      ),
    ),
  ];
}

export async function directories() {
  const dict = await dictionaries();
  return [
    bar("Справочники"),
    ...dirKeys.map((k) => {
      const path = "/directories/" + k;
      return panel(
        dirs[k],
        table(
          ["Код", "Название", "Действия"],
          dict[k].map((v) => {
            const url = path + "/" + encodeURIComponent(v.code);
            return [
              v.code,
              v.name,
              group(
                button("Изменить", () =>
                  edit(
                    "Название",
                    [
                      field("name", "Название", {
                        required: true,
                        value: v.name,
                      }),
                    ],
                    (x) => api(url, "PATCH", x),
                  ),
                ),
                button(
                  "Удалить",
                  () =>
                    remove("Удалить «" + v.name + "»?", () =>
                      api(url, "DELETE"),
                    ),
                  "danger",
                ),
              ),
            ];
          }),
        ),
        button("Добавить", () =>
          edit(
            dirs[k],
            [
              field("code", "Код", { required: true }),
              field("name", "Название", { required: true }),
            ],
            (v) => api(path, "POST", v),
          ),
        ),
      );
    }),
  ];
}

export async function headcount(params, go) {
  const date = params.get("as_of") || today();
  const [data, departments] = await Promise.all([
    api("/statistics/headcount?as_of=" + encodeURIComponent(date)),
    directory("departments"),
  ]);
  return [
    bar("Численность"),
    panel(
      "На выбранную дату",
      form(
        [field("date", "Дата", { type: "date", value: date, required: true })],
        "Показать",
        (v) => go("stats?as_of=" + v.date),
      ),
    ),
    panel(
      "Сотрудников",
      el("strong", "metric", data.total),
      table(
        ["Подразделение", "Численность"],
        data.departments.map((v) => [
          departmentName(departments, v.code),
          v.count,
        ]),
      ),
    ),
  ];
}
