ALTER TABLE public.users ADD COLUMN learning_track text NOT NULL DEFAULT 'self'
    CHECK (learning_track IN ('', 'self', 'go-backend', 'go-fullstack', 'python-backend', 'python-fullstack'));
ALTER TABLE public.users ALTER COLUMN learning_track SET DEFAULT '';

INSERT INTO public.skills (code, name, description) VALUES
    ('python', 'Основы Python', 'Типы, коллекции, функции и виртуальное окружение.'),
    ('fastapi', 'FastAPI', 'Маршруты, модели входа и ответы Python API.'),
    ('python-db', 'Python и PostgreSQL', 'Подключение через Psycopg и параметризованные запросы.'),
    ('python-tests', 'Тесты на Python', 'Проверка функций и HTTP-ответов через pytest.'),
    ('python-backend', 'Запуск Python API', 'Собери API задач, подключи PostgreSQL и запусти сервер.'),
    ('web-ui', 'HTML, CSS и JavaScript', 'Собери форму и сверстай список задач.'),
    ('web-fetch', 'Интерфейс и fetch', 'Свяжи браузер с API и обработай ошибки.'),
    ('go-fullstack', 'Go Full Stack: проект', 'Собери интерфейс задач поверх Go API.'),
    ('python-fullstack', 'Python Full Stack: проект', 'Собери интерфейс задач поверх FastAPI.')
ON CONFLICT (code) DO NOTHING;

-- Протокол и язык запросов общие для обоих направлений.
DELETE FROM public.dependencies d
USING public.skills s, public.skills p
WHERE d.skill_id = s.id AND d.prerequisite_id = p.id
  AND s.code IN ('http', 'sql') AND p.code = 'go';

INSERT INTO public.dependencies (skill_id, prerequisite_id)
SELECT s.id, p.id
FROM (VALUES
    ('http', 'terminal'), ('sql', 'terminal'), ('python', 'terminal'),
    ('fastapi', 'python'), ('fastapi', 'http'),
    ('python-db', 'python'), ('python-db', 'transactions'),
    ('python-tests', 'fastapi'),
    ('python-backend', 'python-tests'), ('python-backend', 'python-db'), ('python-backend', 'git'),
    ('web-ui', 'terminal'), ('web-fetch', 'web-ui'), ('web-fetch', 'http'),
    ('go-fullstack', 'deploy'), ('go-fullstack', 'web-fetch'),
    ('python-fullstack', 'python-backend'), ('python-fullstack', 'web-fetch')
) AS pair(skill_code, prereq_code)
JOIN public.skills s ON s.code = pair.skill_code
JOIN public.skills p ON p.code = pair.prereq_code
ON CONFLICT DO NOTHING;
