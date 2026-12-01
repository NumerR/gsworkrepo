// ============================================================
// Страница статистики: данные подгружаются через fetch с JSON-эндпоинтов
// и рисуются библиотекой Chart.js (подключается с CDN в шаблоне).
// ============================================================

(function () {
    const root = document.getElementById("stats");
    if (!root) return;

    const from = root.dataset.from || "";
    const to = root.dataset.to || "";
    const year = root.dataset.year || "";

    const rub = new Intl.NumberFormat("ru-RU", {
        style: "currency",
        currency: "RUB",
        maximumFractionDigits: 0,
    });

    // Палитра категорий: цвета Material, различимые и в светлой, и в тёмной теме
    const CATEGORY_COLORS = [
        "#6750a4", "#8f4ec9", "#b3529b", "#d05c6f", "#e07a3c", "#c99a2e",
        "#7a9e3a", "#3f9d6b", "#2f8f9d", "#4a72c4", "#7b6bb5", "#9c7b5a",
    ];

    const charts = { category: null, month: null };

    // Номер текущей загрузки: устаревшие ответы игнорируются
    let loadToken = 0;

    function cssVar(name) {
        return getComputedStyle(document.documentElement).getPropertyValue(name).trim();
    }

    // Собирает query-строку из непустых параметров
    function query(params) {
        const search = new URLSearchParams();
        Object.entries(params).forEach(([key, value]) => {
            if (value) search.set(key, value);
        });
        const encoded = search.toString();
        return encoded ? "?" + encoded : "";
    }

    async function loadJSON(url) {
        const response = await fetch(url, {
            headers: { Accept: "application/json" },
            credentials: "same-origin",
        });
        if (!response.ok) throw new Error("HTTP " + response.status);
        return response.json();
    }

    // Русское склонение: 1 трата, 2 траты, 5 трат
    function plural(count, one, few, many) {
        const mod100 = count % 100;
        if (mod100 >= 11 && mod100 <= 14) return many;
        const mod10 = count % 10;
        if (mod10 === 1) return one;
        if (mod10 >= 2 && mod10 <= 4) return few;
        return many;
    }

    function showEmpty(boxId, emptyId, isEmpty, caption) {
        const box = document.getElementById(boxId);
        const empty = document.getElementById(emptyId);
        const captionEl = document.getElementById(emptyId.replace("-empty", "-caption"));

        box.hidden = isEmpty;
        empty.hidden = !isEmpty;
        if (captionEl) captionEl.textContent = caption;
    }

    function renderCategory(data) {
        const items = data.items || [];
        const count = items.reduce((sum, item) => sum + item.count, 0);
        const period = data.from && data.to ? `${data.from} — ${data.to}` : "за всё время";
        const caption = items.length
            ? `${period}: ${rub.format(data.total / 100)} · ${count} ${plural(count, "трата", "траты", "трат")}`
            : period;

        showEmpty("chart-category-box", "chart-category-empty", items.length === 0, caption);
        if (items.length === 0) {
            if (charts.category) charts.category.destroy();
            charts.category = null;
            return;
        }

        const text = cssVar("--on-surface-variant");
        const border = cssVar("--outline-variant");

        // Старый график на этом же canvas должен быть уничтожен:
        // Chart.js не даёт создать второй график на одном элементе.
        if (charts.category) charts.category.destroy();

        charts.category = new Chart(document.getElementById("chart-category"), {
            type: "doughnut",
            data: {
                labels: items.map((item) => item.name),
                datasets: [
                    {
                        data: items.map((item) => item.total / 100),
                        backgroundColor: items.map((_, i) => CATEGORY_COLORS[i % CATEGORY_COLORS.length]),
                        borderColor: cssVar("--surface-container-lowest"),
                        borderWidth: 2,
                        hoverOffset: 8,
                    },
                ],
            },
            options: {
                responsive: true,
                maintainAspectRatio: false,
                plugins: {
                    legend: {
                        position: "bottom",
                        labels: { color: text, boxWidth: 14, padding: 12 },
                    },
                    tooltip: {
                        callbacks: {
                            label: (ctx) => {
                                const item = items[ctx.dataIndex];
                                return ` ${ctx.label}: ${rub.format(ctx.parsed)} (${item.count} ${plural(item.count, "трата", "траты", "трат")})`;
                            },
                        },
                    },
                },
            },
        });
    }

    const MONTH_LABELS = ["Янв", "Фев", "Мар", "Апр", "Май", "Июн", "Июл", "Авг", "Сен", "Окт", "Ноя", "Дек"];

    function renderMonth(data) {
        const items = data.items || [];
        const count = items.reduce((sum, item) => sum + item.count, 0);
        const caption = count
            ? `${data.year} год: ${rub.format(data.total / 100)} · ${count} ${plural(count, "трата", "траты", "трат")}`
            : `${data.year} год`;

        showEmpty("chart-month-box", "chart-month-empty", count === 0, caption);
        if (count === 0) {
            if (charts.month) charts.month.destroy();
            charts.month = null;
            return;
        }

        const text = cssVar("--on-surface-variant");
        const border = cssVar("--outline-variant");

        if (charts.month) charts.month.destroy();

        charts.month = new Chart(document.getElementById("chart-month"), {
            type: "bar",
            data: {
                labels: MONTH_LABELS,
                datasets: [
                    {
                        label: "Траты, ₽",
                        data: items.map((item) => item.total / 100),
                        backgroundColor: cssVar("--primary"),
                        hoverBackgroundColor: cssVar("--primary-container"),
                        borderRadius: 8,
                        maxBarThickness: 42,
                    },
                ],
            },
            options: {
                responsive: true,
                maintainAspectRatio: false,
                scales: {
                    x: { ticks: { color: text }, grid: { display: false } },
                    y: {
                        beginAtZero: true,
                        ticks: { color: text, callback: (value) => rub.format(value) },
                        grid: { color: border },
                    },
                },
                plugins: {
                    legend: { display: false },
                    tooltip: {
                        callbacks: {
                            label: (ctx) => ` ${rub.format(ctx.parsed.y)}`,
                        },
                    },
                },
            },
        });
    }

    // Перерисовка при смене темы: цвета осей и подписей берутся из CSS-переменных,
    // поэтому график должен быть создан заново.
    function reloadCharts() {
        destroyCharts();
        loadAll();
    }

    function destroyCharts() {
        if (charts.category) charts.category.destroy();
        if (charts.month) charts.month.destroy();
        charts.category = null;
        charts.month = null;
    }

    function loadAll() {
        if (typeof Chart === "undefined") {
            showError(
                "chart-category",
                "Не удалось загрузить библиотеку Chart.js — проверьте доступ в интернет",
            );
            return;
        }

        // Номер загрузки: если тема сменилась, пока летели предыдущие запросы,
        // их ответы игнорируются — иначе два графика рисуются в один canvas.
        const token = ++loadToken;

        Promise.all([
            loadJSON("/api/stats/by-category" + query({ from, to })),
            loadJSON("/api/stats/by-month" + query({ year })),
        ])
            .then(([category, month]) => {
                if (token !== loadToken) return;
                renderCategory(category);
                renderMonth(month);
            })
            .catch((error) => {
                if (token !== loadToken) return;
                console.error("stats:", error);
                showError("chart-category", "Не удалось загрузить данные статистики");
            });
    }

    // Показать сообщение вместо графика: канвас прячется, текст выводится рядом.
    function showError(prefix, message) {
        document.getElementById(prefix + "-box").hidden = true;
        const empty = document.getElementById(prefix + "-empty");
        empty.hidden = false;
        empty.textContent = message;
    }

    // Тема меняется переключателем в шапке: он ставит data-theme на <html>.
    // Скрипт темы выставляет тему и при загрузке страницы, поэтому реагируем
    // только на реальную смену значения — иначе графики грузились бы дважды.
    let currentTheme = document.documentElement.dataset.theme;
    new MutationObserver(() => {
        const theme = document.documentElement.dataset.theme;
        if (theme === currentTheme) return;
        currentTheme = theme;
        reloadCharts();
    }).observe(document.documentElement, {
        attributes: true,
        attributeFilter: ["data-theme"],
    });

    loadAll();
})();
