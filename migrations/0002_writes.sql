-- 書き込みが使うもの: プロジェクトの世代・token・利用者と付けた権限・Review の依頼中の印・履歴なしの上限・操作の ID の結果。
-- 新しい表はどれも projects から ON DELETE CASCADE で辿れる (drop がプロジェクトの全部を消す)。

-- generation はプロジェクトを作るたびに振る。drop の後に同じ ID で作り直すと版は 1 から振り直すので、版は世代と組で指す
ALTER TABLE projects ADD COLUMN generation uuid NOT NULL DEFAULT gen_random_uuid();

-- review_open は `reviews new` で作った Review の「依頼中」の印 (判定が入ると外す)。
-- history_floor は写しから戻した記録の履歴なしの上限 (この番号以下で本文の無い改訂は 410)。0 は履歴なしの改訂が無い
ALTER TABLE records ADD COLUMN review_open boolean NOT NULL DEFAULT false;
ALTER TABLE records ADD COLUMN history_floor integer NOT NULL DEFAULT 0 CHECK (history_floor >= 0);
-- deleted_version は記録を消した版 (消していなければ NULL)。base の版の記録の集まりを導き直すときに使う
ALTER TABLE records ADD COLUMN deleted_version bigint CHECK (deleted_version IS NULL OR deleted_version >= 1);

CREATE TABLE api_tokens (
    id           bigserial PRIMARY KEY,
    project      text NOT NULL REFERENCES projects (id) ON DELETE CASCADE,
    name         text NOT NULL CHECK (name ~ '^[^/\s]+/[^/\s]+$'),
    -- hash は token の値の SHA-256 (値そのものは持たない)
    hash         text NOT NULL UNIQUE CHECK (hash ~ '^[0-9a-f]{64}$'),
    scope        text NOT NULL CHECK (scope IN ('read', 'write')),
    expires_at   timestamptz,
    last_used_at timestamptz,
    created_at   timestamptz NOT NULL DEFAULT now(),
    revoked_at   timestamptz
);
-- 名前はプロジェクトの中で、取り消していない token のあいだで一意
CREATE UNIQUE INDEX api_tokens_name ON api_tokens (project, name) WHERE revoked_at IS NULL;

-- 利用者 (ブラウザのログイン) と、プロジェクトごとに付けた権限。ログインの口は後の PR で足す。
-- 人の主体は forge とユーザー ID の組 (gitea#12・github#3456789) で、名前では決めない (改名しても権限は本人の ID に残る)。
-- login は権限を付けた時点のユーザー名 (表示と版の「書いた人」に使う)
CREATE TABLE users (
    forge      text NOT NULL CHECK (forge IN ('gitea', 'github')),
    user_id    bigint NOT NULL CHECK (user_id > 0),
    login      text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (forge, user_id)
);

CREATE TABLE user_grants (
    project    text NOT NULL REFERENCES projects (id) ON DELETE CASCADE,
    forge      text NOT NULL,
    user_id    bigint NOT NULL,
    scope      text NOT NULL CHECK (scope IN ('read', 'write')),
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (project, forge, user_id),
    FOREIGN KEY (forge, user_id) REFERENCES users (forge, user_id) ON DELETE CASCADE
);

-- op_results は操作の ID (opId) の結果。7 日持つ。世代は持たない (返すときに今の世代を付ける)
CREATE TABLE op_results (
    project     text NOT NULL REFERENCES projects (id) ON DELETE CASCADE,
    op_id       uuid NOT NULL,
    fingerprint text NOT NULL CHECK (fingerprint ~ '^[0-9a-f]{64}$'),
    result      jsonb NOT NULL,
    created_at  timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (project, op_id)
);
CREATE INDEX op_results_created ON op_results (created_at);
