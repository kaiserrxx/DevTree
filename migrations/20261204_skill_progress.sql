BEGIN;

CREATE TABLE IF NOT EXISTS public.skill_progress (
    profile_id text NOT NULL,
    skill_id integer NOT NULL REFERENCES public.skills (id) ON DELETE CASCADE,
    status text NOT NULL DEFAULT 'not_started',
    first_studied_at timestamptz,
    PRIMARY KEY (profile_id, skill_id),
    CONSTRAINT skill_progress_status_check CHECK (status IN (
        'not_started',
        'started',
        'almost_done',
        'studied',
        'needs_practice',
        'not_understood'
    )),
    CONSTRAINT skill_progress_studied_date_check CHECK (
        status <> 'studied' OR first_studied_at IS NOT NULL
    )
);

-- Переносим старые отметки и их даты в демопрофиль.
INSERT INTO public.skill_progress (profile_id, skill_id, status, first_studied_at)
SELECT 'demo', skill_id, 'studied', studied_at
FROM public.progress
ON CONFLICT (profile_id, skill_id) DO NOTHING;

COMMIT;
