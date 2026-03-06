CREATE TABLE IF NOT EXISTS polls (
    id          BIGSERIAL PRIMARY KEY,
    slug        VARCHAR(12) NOT NULL UNIQUE,
    question    TEXT NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS options (
    id          BIGSERIAL PRIMARY KEY,
    poll_id     BIGINT NOT NULL REFERENCES polls(id) ON DELETE CASCADE,
    text        TEXT NOT NULL,
    vote_count  BIGINT NOT NULL DEFAULT 0,
    position    SMALLINT NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS votes (
    id          BIGSERIAL PRIMARY KEY,
    poll_id     BIGINT NOT NULL REFERENCES polls(id) ON DELETE CASCADE,
    option_id   BIGINT NOT NULL REFERENCES options(id) ON DELETE CASCADE,
    voter_ip    INET NOT NULL,
    voted_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE(poll_id, voter_ip)
);
