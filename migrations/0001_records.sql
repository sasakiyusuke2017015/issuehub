-- 記録の正本 (プロジェクト・番号・記録・改訂・版) と、今の改訂の文書から導出した表。
-- 導出した表 (record_fields 以降と derived) は今の改訂から作り直せる。

CREATE TABLE projects (
    id                  text PRIMARY KEY CHECK (id ~ '^[a-z0-9][a-z0-9-]{0,62}$'),
    name                text NOT NULL,
    forge               text CHECK (forge IN ('gitea', 'github')),
    repo                text CHECK (repo ~ '^[^/\s]+/[^/\s]+$'),
    base_branch         text NOT NULL,
    -- outputs_name は画像の置き場の表示に使う記録の置き場の名前、review_target_since は `対象版` を求める Review の作成日の下限 (空なら見ない)
    outputs_name        text NOT NULL,
    review_target_since text NOT NULL,
    version             bigint NOT NULL DEFAULT 0 CHECK (version >= 0),
    frozen              boolean NOT NULL DEFAULT false,
    created_at          timestamptz NOT NULL DEFAULT now(),
    CHECK ((forge IS NULL) = (repo IS NULL))
);

CREATE TABLE number_counters (
    project text NOT NULL REFERENCES projects (id) ON DELETE CASCADE,
    prefix  text NOT NULL CHECK (prefix IN ('P', 'R', 'I', 'A', 'F', 'N')),
    next    integer NOT NULL CHECK (next >= 1),
    PRIMARY KEY (project, prefix)
);

CREATE TABLE changesets (
    project    text NOT NULL REFERENCES projects (id) ON DELETE CASCADE,
    version    bigint NOT NULL CHECK (version >= 1),
    author     text NOT NULL,
    channel    text NOT NULL CHECK (channel IN ('api', 'mcp', 'web', 'import')),
    message    text NOT NULL,
    record_ids text[] NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (project, version)
);

CREATE TABLE records (
    project          text NOT NULL REFERENCES projects (id) ON DELETE CASCADE,
    id               text NOT NULL,
    kind             text NOT NULL CHECK (kind IN ('plan', 'review', 'issue', 'audit', 'flow', 'ledger', 'note')),
    prefix           text NOT NULL,
    number           integer NOT NULL CHECK (number >= 0),
    slug             text NOT NULL,
    current_revision integer NOT NULL CHECK (current_revision >= 1),
    human_state      text NOT NULL DEFAULT '' CHECK (human_state IN ('', 'withdrawn', 'wontdo')),
    deleted          boolean NOT NULL DEFAULT false,
    PRIMARY KEY (project, id)
);
CREATE INDEX records_order ON records (project, prefix, number);

CREATE TABLE record_revisions (
    project     text NOT NULL,
    record_id   text NOT NULL,
    revision    integer NOT NULL CHECK (revision >= 1),
    version     bigint NOT NULL,
    body        text NOT NULL,
    human_state text NOT NULL CHECK (human_state IN ('', 'withdrawn', 'wontdo')),
    sha256      text NOT NULL CHECK (sha256 ~ '^[0-9a-f]{64}$'),
    PRIMARY KEY (project, record_id, revision),
    FOREIGN KEY (project, record_id) REFERENCES records (project, id) ON DELETE CASCADE,
    FOREIGN KEY (project, version) REFERENCES changesets (project, version) ON DELETE CASCADE
);

-- ── 導出した表 (今の改訂から作り直せる) ──

CREATE TABLE record_fields (
    project   text NOT NULL,
    record_id text NOT NULL,
    key       text NOT NULL,
    value     text NOT NULL,
    PRIMARY KEY (project, record_id, key),
    FOREIGN KEY (project, record_id) REFERENCES records (project, id) ON DELETE CASCADE
);

CREATE TABLE record_links (
    project    text NOT NULL,
    record_id  text NOT NULL,
    ord        integer NOT NULL,
    rel        text NOT NULL,
    target     text NOT NULL,
    target_id  text,
    target_row text,
    note       text NOT NULL,
    PRIMARY KEY (project, record_id, ord),
    FOREIGN KEY (project, record_id) REFERENCES records (project, id) ON DELETE CASCADE
);
CREATE INDEX record_links_target ON record_links (project, target_id);

CREATE TABLE progress_rows (
    project   text NOT NULL,
    record_id text NOT NULL,
    ord       integer NOT NULL,
    kind      text NOT NULL,
    row_id    text NOT NULL,
    body      text NOT NULL,
    state     text NOT NULL,
    ref       text NOT NULL,
    PRIMARY KEY (project, record_id, ord),
    FOREIGN KEY (project, record_id) REFERENCES records (project, id) ON DELETE CASCADE
);

CREATE TABLE flow_rows (
    project   text NOT NULL,
    record_id text NOT NULL,
    ord       integer NOT NULL,
    section   text NOT NULL CHECK (section IN ('conditions', 'issues', 'plans')),
    data      jsonb NOT NULL,
    PRIMARY KEY (project, record_id, ord),
    FOREIGN KEY (project, record_id) REFERENCES records (project, id) ON DELETE CASCADE
);

CREATE TABLE verify_steps (
    project      text NOT NULL,
    record_id    text NOT NULL,
    ord          integer NOT NULL,
    section      text NOT NULL,
    step_no      integer NOT NULL,
    mark         text NOT NULL CHECK (mark IN ('open', 'ok', 'ng')),
    body         text NOT NULL,
    record_date  text,
    record_owner text,
    record_note  text,
    PRIMARY KEY (project, record_id, ord),
    FOREIGN KEY (project, record_id) REFERENCES records (project, id) ON DELETE CASCADE
);

CREATE TABLE ledger_rows (
    project   text NOT NULL,
    record_id text NOT NULL,
    ord       integer NOT NULL,
    row_id    text NOT NULL,
    body      text NOT NULL,
    owner     text NOT NULL,
    due       text NOT NULL,
    state     text NOT NULL,
    record    text NOT NULL,
    PRIMARY KEY (project, record_id, ord),
    FOREIGN KEY (project, record_id) REFERENCES records (project, id) ON DELETE CASCADE
);

-- derived は記録ごとの生成物の写し: 生成物を差し込んだ文書と、そこから読んだ題名・ステータス・状態。version の版で導いた
CREATE TABLE derived (
    project   text NOT NULL,
    record_id text NOT NULL,
    version   bigint NOT NULL,
    title     text NOT NULL,
    status    text NOT NULL,
    state     text NOT NULL,
    body      text NOT NULL,
    PRIMARY KEY (project, record_id),
    FOREIGN KEY (project, record_id) REFERENCES records (project, id) ON DELETE CASCADE
);
