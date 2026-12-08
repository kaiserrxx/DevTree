CREATE TABLE IF NOT EXISTS public.skills (
    id integer GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    code text NOT NULL UNIQUE,
    name text NOT NULL,
    description text NOT NULL
);

CREATE TABLE IF NOT EXISTS public.dependencies (
    skill_id integer NOT NULL REFERENCES public.skills(id) ON DELETE CASCADE,
    prerequisite_id integer NOT NULL REFERENCES public.skills(id) ON DELETE CASCADE,
    PRIMARY KEY (skill_id, prerequisite_id)
);

CREATE TABLE IF NOT EXISTS public.progress (
    skill_id integer PRIMARY KEY REFERENCES public.skills(id) ON DELETE CASCADE,
    studied_at timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP
);

INSERT INTO public.skills (code, name, description) VALUES
    ('go', 'Go', 'Язык программирования для создания серверных приложений.'),
    ('http', 'HTTP', 'Протокол обмена данными между клиентом и сервером.'),
    ('sql', 'SQL', 'Язык запросов для работы с базами данных.'),
    ('rest', 'REST API', 'Способ организации взаимодействия между клиентом и сервером.'),
    ('postgresql', 'PostgreSQL', 'База данных, которую мы используем в проекте DevTree.')
ON CONFLICT (code) DO NOTHING;

INSERT INTO public.dependencies (skill_id, prerequisite_id)
SELECT skill.id, prerequisite.id
FROM (VALUES ('http', 'go'), ('sql', 'go'), ('rest', 'http'), ('postgresql', 'sql')) AS pair(skill_code, prerequisite_code)
JOIN public.skills AS skill ON skill.code = pair.skill_code
JOIN public.skills AS prerequisite ON prerequisite.code = pair.prerequisite_code
ON CONFLICT DO NOTHING;
