CREATE TABLE songs (
    id text PRIMARY KEY,
    title text NOT NULL,
    artist text NOT NULL,
    status text NOT NULL,
    original_path text NOT NULL,
    audio_path text,
    duration_seconds double precision,
    created_at timestamptz NOT NULL DEFAULT now()
);
