(function () {
  const e = React.createElement;
  const API = "";
  const typeLabels = {
    circle: "Круг",
    rectangle: "Прямоугольник",
    triangle: "Треугольник",
    sphere: "Сфера"
  };

  function useApi(token, role) {
    return React.useCallback(async (path, options) => {
      const response = await fetch(API + path, {
        ...options,
        headers: {
          "Content-Type": "application/json",
          "X-Auth-Token": token || "",
          ...(options && options.headers ? options.headers : {})
        }
      });
      const data = await response.json();
      if (!response.ok) throw new Error(data.error || "Ошибка запроса");
      return data;
    }, [token, role]);
  }

  function App() {
    const [tab, setTab] = React.useState("figures");
    const [token, setToken] = React.useState(localStorage.getItem("authToken") || "");
    const [currentUser, setCurrentUser] = React.useState(null);
    const [stats, setStats] = React.useState(null);
    const [toast, setToast] = React.useState("");
    const role = currentUser ? currentUser.role : "viewer";
    const api = useApi(token, role);

    const notify = React.useCallback((message) => {
      setToast(message);
      setTimeout(() => setToast(""), 3200);
    }, []);

    const refreshStats = React.useCallback(() => {
      api("/api/stats").then(setStats).catch((error) => notify(error.message));
    }, [api, notify]);

    React.useEffect(() => {
      if (!token) {
        setCurrentUser(null);
        refreshStats();
        return;
      }
      api("/api/auth/me")
        .then(setCurrentUser)
        .catch(() => {
          localStorage.removeItem("authToken");
          setToken("");
          setCurrentUser(null);
        })
        .finally(refreshStats);
    }, [token, api, refreshStats]);

    const saveAuth = React.useCallback((payload) => {
      localStorage.setItem("authToken", payload.token);
      setToken(payload.token);
      setCurrentUser(payload.user);
      notify(`Вход выполнен: ${payload.user.name}`);
    }, [notify]);

    const logout = React.useCallback(async () => {
      if (token) {
        await api("/api/auth/logout", { method: "POST" }).catch(() => null);
      }
      localStorage.removeItem("authToken");
      setToken("");
      setCurrentUser(null);
      notify("Вы вышли из системы.");
      refreshStats();
    }, [api, token, notify, refreshStats]);

    return e("div", { className: "app-shell" },
      e("aside", { className: "sidebar" },
        e("div", { className: "brand" },
          e("div", { className: "brand-title" }, "Geometry Figure"),
          e("div", { className: "brand-subtitle" }, "Каталог геометрических фигур с расчетом площади, периметра и объема")
        ),
        e("nav", { className: "nav" },
          ["figures", "categories", "users", "calculations"].map((item) =>
            e("button", { key: item, className: tab === item ? "active" : "", onClick: () => setTab(item) }, navTitle(item))
          )
        ),
        e(AuthPanel, { api, currentUser, role, saveAuth, logout })
      ),
      e("main", { className: "content" },
        e(PageHead, { tab }),
        stats && e(Stats, { stats }),
        tab === "figures" && e(FiguresPage, { api, notify, refreshStats, role }),
        tab === "categories" && e(CategoriesPage, { api, notify, refreshStats }),
        tab === "users" && e(UsersPage, { api, notify, refreshStats }),
        tab === "calculations" && e(CalculationsPage, { api, notify, refreshStats }),
        toast && e("div", { className: "toast" }, toast)
      )
    );
  }

  function AuthPanel({ api, currentUser, role, saveAuth, logout }) {
    const [mode, setMode] = React.useState("login");
    const [form, setForm] = React.useState({
      name: "",
      email: "valeriy.chechetin@example.com",
      password: "admin123",
      age: ""
    });

    const submit = async (event) => {
      event.preventDefault();
      const path = mode === "login" ? "/api/auth/login" : "/api/auth/register";
      const body = mode === "login"
        ? { email: form.email, password: form.password }
        : { name: form.name, email: form.email, password: form.password, age: form.age ? Number(form.age) : null };
      const payload = await api(path, { method: "POST", body: JSON.stringify(body) });
      saveAuth(payload);
    };

    if (currentUser) {
      return e("div", { className: "role-box" },
        e("label", null, "Авторизация"),
        e("div", { className: "auth-card" },
          e("strong", null, currentUser.name),
          e("span", { className: "badge" }, role),
          e("div", { className: "small" }, currentUser.email)
        ),
        e("button", { className: "btn secondary", onClick: logout }, "Выйти")
      );
    }

    return e("div", { className: "role-box" },
      e("label", null, mode === "login" ? "Вход" : "Регистрация"),
      e("form", { className: "form", onSubmit: submit },
        mode === "register" && field("Имя", e("input", { value: form.name, onChange: (ev) => setForm({ ...form, name: ev.target.value }), required: true })),
        field("Email", e("input", { type: "email", value: form.email, onChange: (ev) => setForm({ ...form, email: ev.target.value }), required: true })),
        field("Пароль", e("input", { type: "password", minLength: 6, value: form.password, onChange: (ev) => setForm({ ...form, password: ev.target.value }), required: true })),
        mode === "register" && field("Возраст", e("input", { type: "number", min: "0", max: "120", value: form.age, onChange: (ev) => setForm({ ...form, age: ev.target.value }) })),
        e("button", { className: "btn" }, mode === "login" ? "Войти" : "Зарегистрироваться")
      ),
      e("button", { className: "btn secondary", onClick: () => setMode(mode === "login" ? "register" : "login") }, mode === "login" ? "Создать аккаунт" : "Уже есть аккаунт"),
      e("div", { className: "small" }, "Демо admin: valeriy.chechetin@example.com / admin123")
    );
  }

  function navTitle(tab) {
    return { figures: "Фигуры", categories: "Категории", users: "Пользователи", calculations: "Расчеты" }[tab];
  }

  function PageHead({ tab }) {
    const copy = {
      figures: ["Геометрические фигуры", "CRUD для фигур и автоматический расчет параметров по формулам."],
      categories: ["Категории", "Справочник для группировки плоских и пространственных фигур."],
      users: ["Пользователи", "Эндпоинты GET /users, GET /users/:id и POST /users с проверкой email."],
      calculations: ["Журнал расчетов", "История вычислений площади, периметра и объема по выбранным фигурам."]
    }[tab];
    return e("div", { className: "page-head" },
      e("div", null, e("h1", null, copy[0]), e("p", null, copy[1]))
    );
  }

  function Stats({ stats }) {
    const items = [
      ["Пользователи", stats.users],
      ["Категории", stats.categories],
      ["Фигуры", stats.figures],
      ["Суммарная площадь", stats.totalArea]
    ];
    return e("section", { className: "stats" },
      items.map(([label, value]) => e("div", { className: "stat", key: label }, e("span", null, label), e("b", null, value)))
    );
  }

  function FiguresPage({ api, notify, refreshStats, role }) {
    const emptyForm = { name: "", categoryId: "1", type: "circle", color: "#2878d8", dimensions: { radius: 5 } };
    const [items, setItems] = React.useState([]);
    const [categories, setCategories] = React.useState([]);
    const [form, setForm] = React.useState(emptyForm);
    const [editing, setEditing] = React.useState(null);

    const load = React.useCallback(async () => {
      setItems(await api("/api/figures"));
      setCategories(await api("/api/categories"));
    }, [api]);

    React.useEffect(() => { load().catch((error) => notify(error.message)); }, [load, notify]);

    const submit = async (event) => {
      event.preventDefault();
      const method = editing ? "PUT" : "POST";
      const path = editing ? `/api/figures/${editing}` : "/api/figures";
      await api(path, { method, body: JSON.stringify(form) });
      setForm(emptyForm);
      setEditing(null);
      await load();
      refreshStats();
      notify("Фигура сохранена.");
    };

    const setType = (type) => {
      const dimensions = type === "rectangle" ? { width: 8, height: 4 } : type === "triangle" ? { base: 6, height: 4, sideA: 5, sideB: 5, sideC: 6 } : { radius: 5 };
      setForm({ ...form, type, dimensions });
    };

    return e("section", { className: "grid" },
      e("div", { className: "panel" },
        e("h2", null, editing ? "Редактирование фигуры" : "Новая фигура"),
        e("form", { className: "form", onSubmit: submit },
          field("Название", e("input", { value: form.name, onChange: (ev) => setForm({ ...form, name: ev.target.value }), required: true })),
          field("Категория", e("select", { value: form.categoryId, onChange: (ev) => setForm({ ...form, categoryId: ev.target.value }) },
            categories.map((category) => e("option", { key: category.id, value: category.id }, category.name))
          )),
          field("Тип", e("select", { value: form.type, onChange: (ev) => setType(ev.target.value) },
            Object.entries(typeLabels).map(([value, label]) => e("option", { key: value, value }, label))
          )),
          field("Цвет", e("input", { type: "color", value: form.color, onChange: (ev) => setForm({ ...form, color: ev.target.value }) })),
          e(DimensionsEditor, { form, setForm }),
          e("div", { className: "button-row" },
            e("button", { className: "btn", disabled: role === "viewer" }, "Сохранить"),
            editing && e("button", { type: "button", className: "btn secondary", onClick: () => { setEditing(null); setForm(emptyForm); } }, "Отмена")
          )
        )
      ),
      e("div", { className: "panel" },
        e("h2", null, "Каталог фигур"),
        e(Table, { empty: "Фигуры не найдены" },
          e("thead", null, e("tr", null, ["Цвет", "Название", "Тип", "Категория", "Площадь", "Периметр/объем", ""].map((h) => e("th", { key: h }, h)))),
          e("tbody", null, items.map((item) => e("tr", { key: item.id },
            e("td", null, e("span", { className: "swatch", style: { background: item.color } })),
            e("td", null, item.name),
            e("td", null, e("span", { className: "badge" }, typeLabels[item.type])),
            e("td", null, item.category),
            e("td", null, item.metrics.area),
            e("td", null, item.metrics.perimeter || item.metrics.volume || "-"),
            e("td", null, e("div", { className: "button-row" },
              e("button", { className: "btn secondary", onClick: () => { setEditing(item.id); setForm({ ...item, categoryId: String(item.categoryId) }); } }, "Изм."),
              e("button", { className: "btn danger", disabled: role === "viewer", onClick: async () => { await api(`/api/figures/${item.id}`, { method: "DELETE" }); await load(); refreshStats(); notify("Фигура удалена."); } }, "Удалить")
            ))
          )))
        )
      )
    );
  }

  function DimensionsEditor({ form, setForm }) {
    const setDimension = (key, value) => setForm({ ...form, dimensions: { ...form.dimensions, [key]: Number(value) } });
    const keys = form.type === "rectangle" ? ["width", "height"] : form.type === "triangle" ? ["base", "height", "sideA", "sideB", "sideC"] : ["radius"];
    const labels = { width: "Ширина", height: "Высота", radius: "Радиус", base: "Основание", sideA: "Сторона A", sideB: "Сторона B", sideC: "Сторона C" };
    return e(React.Fragment, null, keys.map((key) => field(labels[key], e("input", { type: "number", step: "0.1", min: "0.1", value: form.dimensions[key] || "", onChange: (ev) => setDimension(key, ev.target.value), required: ["radius", "width", "height", "base"].includes(key) }))));
  }

  function CategoriesPage({ api, notify, refreshStats }) {
    const [items, setItems] = React.useState([]);
    const [form, setForm] = React.useState({ name: "", description: "" });
    const load = React.useCallback(() => api("/api/categories").then(setItems), [api]);
    React.useEffect(() => { load().catch((error) => notify(error.message)); }, [load, notify]);
    const submit = async (event) => {
      event.preventDefault();
      await api("/api/categories", { method: "POST", body: JSON.stringify(form) });
      setForm({ name: "", description: "" });
      await load();
      refreshStats();
      notify("Категория создана.");
    };
    return e("section", { className: "grid" },
      e("div", { className: "panel" }, e("h2", null, "Новая категория"), e("form", { className: "form", onSubmit: submit },
        field("Название", e("input", { value: form.name, onChange: (ev) => setForm({ ...form, name: ev.target.value }), required: true })),
        field("Описание", e("textarea", { value: form.description, onChange: (ev) => setForm({ ...form, description: ev.target.value }) })),
        e("button", { className: "btn" }, "Добавить")
      )),
      e("div", { className: "panel" }, e("h2", null, "Справочник"), e(Table, { empty: "Категорий нет" },
        e("thead", null, e("tr", null, ["Название", "Описание", "Фигур", ""].map((h) => e("th", { key: h }, h)))),
        e("tbody", null, items.map((item) => e("tr", { key: item.id },
          e("td", null, item.name), e("td", null, item.description), e("td", null, item.figureCount),
          e("td", null, e("button", { className: "btn danger", onClick: async () => { await api(`/api/categories/${item.id}`, { method: "DELETE" }); await load(); refreshStats(); notify("Категория удалена."); } }, "Удалить"))
        )))
      ))
    );
  }

  function UsersPage({ api, notify, refreshStats }) {
    const [items, setItems] = React.useState([]);
    const [form, setForm] = React.useState({ name: "", email: "", password: "", age: "", role: "viewer" });
    const load = React.useCallback(() => api("/users").then(setItems), [api]);
    React.useEffect(() => { load().catch((error) => notify(error.message)); }, [load, notify]);
    const submit = async (event) => {
      event.preventDefault();
      await api("/users", { method: "POST", body: JSON.stringify(form) });
      setForm({ name: "", email: "", password: "", age: "", role: "viewer" });
      await load();
      refreshStats();
      notify("Пользователь создан.");
    };
    return e("section", { className: "grid" },
      e("div", { className: "panel" }, e("h2", null, "Новый пользователь"), e("form", { className: "form", onSubmit: submit },
        field("Имя", e("input", { value: form.name, onChange: (ev) => setForm({ ...form, name: ev.target.value }), required: true })),
        field("Email", e("input", { type: "email", value: form.email, onChange: (ev) => setForm({ ...form, email: ev.target.value }), required: true })),
        field("Пароль", e("input", { type: "password", minLength: 6, value: form.password, onChange: (ev) => setForm({ ...form, password: ev.target.value }), required: true })),
        field("Возраст", e("input", { type: "number", min: "0", max: "120", value: form.age, onChange: (ev) => setForm({ ...form, age: ev.target.value }) })),
        field("Роль", e("select", { value: form.role, onChange: (ev) => setForm({ ...form, role: ev.target.value }) }, ["viewer", "editor", "admin"].map((role) => e("option", { key: role, value: role }, role)))),
        e("button", { className: "btn" }, "Создать")
      )),
      e("div", { className: "panel" }, e("h2", null, "Список пользователей"), e(Table, { empty: "Пользователей нет" },
        e("thead", null, e("tr", null, ["ID", "Имя", "Email", "Возраст", "Роль"].map((h) => e("th", { key: h }, h)))),
        e("tbody", null, items.map((item) => e("tr", { key: item.id }, e("td", null, item.id), e("td", null, item.name), e("td", null, item.email), e("td", null, item.age || "-"), e("td", null, e("span", { className: "badge" }, item.role)))))
      ))
    );
  }

  function CalculationsPage({ api, notify, refreshStats }) {
    const [figures, setFigures] = React.useState([]);
    const [users, setUsers] = React.useState([]);
    const [items, setItems] = React.useState([]);
    const [form, setForm] = React.useState({ figureId: "1", userId: "1" });
    const load = React.useCallback(async () => {
      const [figureData, userData, calcData] = await Promise.all([api("/api/figures"), api("/users"), api("/api/calculations")]);
      setFigures(figureData);
      setUsers(userData);
      setItems(calcData);
      if (figureData[0]) setForm((value) => ({ ...value, figureId: String(value.figureId || figureData[0].id) }));
      if (userData[0]) setForm((value) => ({ ...value, userId: String(value.userId || userData[0].id) }));
    }, [api]);
    React.useEffect(() => { load().catch((error) => notify(error.message)); }, [load, notify]);
    const submit = async (event) => {
      event.preventDefault();
      await api("/api/calculations", { method: "POST", body: JSON.stringify(form) });
      await load();
      refreshStats();
      notify("Расчет добавлен в журнал.");
    };
    return e("section", { className: "grid" },
      e("div", { className: "panel" }, e("h2", null, "Выполнить расчет"), e("form", { className: "form", onSubmit: submit },
        field("Фигура", e("select", { value: form.figureId, onChange: (ev) => setForm({ ...form, figureId: ev.target.value }) }, figures.map((figure) => e("option", { key: figure.id, value: figure.id }, figure.name)))),
        field("Пользователь", e("select", { value: form.userId, onChange: (ev) => setForm({ ...form, userId: ev.target.value }) }, users.map((user) => e("option", { key: user.id, value: user.id }, user.name)))),
        e("button", { className: "btn" }, "Рассчитать")
      )),
      e("div", { className: "panel" }, e("h2", null, "История"), e(Table, { empty: "Расчетов пока нет" },
        e("thead", null, e("tr", null, ["Фигура", "Пользователь", "Площадь", "Периметр", "Объем", "Формула"].map((h) => e("th", { key: h }, h)))),
        e("tbody", null, items.map((item) => e("tr", { key: item.id }, e("td", null, item.figure), e("td", null, item.user), e("td", null, item.area || "-"), e("td", null, item.perimeter || "-"), e("td", null, item.volume || "-"), e("td", null, item.formula))))
      ))
    );
  }

  function field(label, control) {
    return e("div", { className: "form-row" }, e("label", null, label), control);
  }

  function Table({ children, empty }) {
    return children ? e("div", { className: "table-wrap" }, e("table", null, children)) : e("div", { className: "empty" }, empty);
  }

  ReactDOM.createRoot(document.getElementById("root")).render(e(App));
})();
