-- 10초 이상 청취한 재생 세션을 기록한다.
CREATE TABLE IF NOT EXISTS play_events (
    event_id text PRIMARY KEY,
    song_id text NOT NULL REFERENCES songs(id),
    session_id text NOT NULL,
    occurred_at timestamptz NOT NULL,
    recorded_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (song_id, session_id)
);

-- 곡별 누적 재생 횟수를 저장한다.
CREATE TABLE IF NOT EXISTS song_play_stats (
    song_id text PRIMARY KEY REFERENCES songs(id),
    play_count bigint NOT NULL DEFAULT 0
);
