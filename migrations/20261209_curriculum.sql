INSERT INTO public.skills (code, name, description) VALUES
    ('terminal', 'Терминал и Linux', 'Научись работать с файлами, переменными окружения, процессами и логами из терминала.'),
    ('git', 'Git и GitHub', 'Разберись с коммитами, ветками, pull request и совместной работой над кодом.'),
    ('go', 'Go', 'Освой типы, функции, структуры и коллекции. Собери первую программу для учёта задач.'),
    ('go-errors', 'Ошибки и интерфейсы Go', 'Научись различать причины ошибок, проектировать небольшие интерфейсы и передавать контекст.'),
    ('http', 'HTTP', 'Разбери запросы, ответы, методы, статусы и заголовки. Запусти сервер на net/http.'),
    ('json', 'JSON и валидация', 'Преобразуй JSON в структуры Go, проверяй поля и возвращай понятные ошибки.'),
    ('rest', 'REST API', 'Спроектируй API задач с ресурсами, методами и понятными ответами для клиентов.'),
    ('sql', 'SQL', 'Пиши запросы с фильтрацией, JOIN и группировкой. Получай сводки прямо из таблиц.'),
    ('postgresql', 'PostgreSQL', 'Спроектируй таблицы, ключи и ограничения. Настрой миграции и подключение к базе.'),
    ('transactions', 'Транзакции и индексы', 'Сохраняй связанные данные атомарно и проверяй планы запросов через EXPLAIN.'),
    ('pgx', 'Go и PostgreSQL', 'Подключи pgx, работай с пулом, параметризованными запросами и транзакциями из Go.'),
    ('testing', 'Тестирование Go', 'Проверь функции и HTTP-обработчики через testing и httptest, включая ошибки и границы.'),
    ('auth', 'Аккаунты и сессии', 'Разберись с регистрацией, сессионными cookie и проверкой принадлежности данных.'),
    ('docker', 'Docker и Compose', 'Упакуй приложение в образ и запусти Go и PostgreSQL вместе с постоянным томом.'),
    ('deploy', 'Деплой и наблюдение', 'Подготовь конфигурацию, проверки готовности, логи и безопасное завершение сервера.')
ON CONFLICT (code) DO UPDATE SET description = EXCLUDED.description;

INSERT INTO public.dependencies (skill_id, prerequisite_id)
SELECT skill.id, prerequisite.id
FROM (VALUES
    ('git', 'terminal'),
    ('go', 'terminal'),
    ('go-errors', 'go'),
    ('http', 'go'),
    ('json', 'go'),
    ('rest', 'http'),
    ('rest', 'json'),
    ('sql', 'go'),
    ('postgresql', 'sql'),
    ('transactions', 'postgresql'),
    ('pgx', 'go-errors'),
    ('pgx', 'transactions'),
    ('testing', 'go-errors'),
    ('testing', 'rest'),
    ('auth', 'rest'),
    ('auth', 'pgx'),
    ('docker', 'git'),
    ('docker', 'pgx'),
    ('deploy', 'auth'),
    ('deploy', 'docker'),
    ('deploy', 'testing')
) AS pair(skill_code, prerequisite_code)
JOIN public.skills AS skill ON skill.code = pair.skill_code
JOIN public.skills AS prerequisite ON prerequisite.code = pair.prerequisite_code
ON CONFLICT DO NOTHING;
