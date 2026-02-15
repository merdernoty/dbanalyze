MVP

dbanalyze - минималистичный CLI-профайлер PostgreSQL.
Инструмент снимает периодические снапшоты pg_stat_statements, хранит их локально и показывает самые дорогие запросы за выбранный интервал времени, а не с момента запуска БД.

Позволяет быстро находить актуальные bottleneck-запросы без Prometheus, Grafana и серверной инфраструктуры.

---

**`dbanalyze init`**
Инициализация локального хранилища.

* создаёт `~/.dbanalyze/`
* создаёт `config.yaml`
* создаёт SQLite `state.db`
* создаёт таблицы `projects`, `fingerprints`, `snapshots`

---

**`dbanalyze connect --name <alias> --dsn <dsn>`**
Регистрация PostgreSQL источника.

* сохраняет DSN под alias
* проверяет подключение
* проверяет доступность `pg_stat_statements`
* делает проект активным

---

**`dbanalyze collect --once | --interval <duration>`**
Снятие снапшотов статистики.

* читает `pg_stat_statements`
* сохраняет fingerprints запросов
* сохраняет метрики: `calls`, `total_exec_time`, `mean_exec_time`, `captured_at`
* формирует временной ряд

---

**`dbanalyze top --limit N --window <duration>`**
Поиск дорогих запросов за период.

* выбирает два снапшота (T1, T2)
* считает дельту счётчиков
* сортирует по `delta_total_time`
* фильтрует служебные запросы инструмента

Показывает реальные тяжёлые запросы за указанный интервал, а не за аптайм PostgreSQL.
