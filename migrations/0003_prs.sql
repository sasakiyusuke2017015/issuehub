-- forge とのつながり: PR の状態・基準ブランチにマージされた PR の変更ファイルと取り終えた期間・webhook の配信の ID。
-- どの表も projects から ON DELETE CASCADE で辿れる (drop がプロジェクトの全部を消し、作り直したプロジェクトは引き継がない)。

-- pr_version は pr_states の行が変わるたびに 1 進む (記録の版とは別。画面の自動の更新が見る)
ALTER TABLE projects ADD COLUMN pr_version bigint NOT NULL DEFAULT 0 CHECK (pr_version >= 0);

-- 確認待ちの行・レビュー待ちの行・開いた Plan の終端でないコード行が指す PR と、webhook で受けた PR の状態。
-- 行が無い PR は未取得 (unfetched)。merged_at はマージした時刻 (マージしていなければ NULL)
CREATE TABLE pr_states (
    project    text NOT NULL REFERENCES projects (id) ON DELETE CASCADE,
    number     integer NOT NULL CHECK (number > 0),
    repo       text NOT NULL,
    state      text NOT NULL CHECK (state IN ('open', 'closed', 'merged')),
    merged_at  timestamptz,
    head_sha   text NOT NULL DEFAULT '',
    fetched_at timestamptz NOT NULL,
    PRIMARY KEY (project, number),
    CHECK ((state = 'merged') = (merged_at IS NOT NULL))
);

-- 基準ブランチにマージされた PR が変えたファイル (済んでいる疑いのファイルの重なり)。一覧で取った PR は pr_states に書かない
CREATE TABLE pr_files (
    project   text NOT NULL REFERENCES projects (id) ON DELETE CASCADE,
    number    integer NOT NULL CHECK (number > 0),
    merged_at timestamptz NOT NULL,
    base      text NOT NULL,
    path      text NOT NULL,
    PRIMARY KEY (project, number, path)
);

-- 変更ファイルを取り終えたマージの時刻の期間 [range_start, range_end)。重なる期間は保存のときに 1 つにまとめる
CREATE TABLE pr_file_ranges (
    project     text NOT NULL REFERENCES projects (id) ON DELETE CASCADE,
    range_start timestamptz NOT NULL,
    range_end   timestamptz NOT NULL,
    PRIMARY KEY (project, range_start),
    CHECK (range_start < range_end)
);

-- 受けた Gitea の webhook の配信の ID (同じ ID は 2 回目から何もしない)
CREATE TABLE webhook_deliveries (
    project     text NOT NULL REFERENCES projects (id) ON DELETE CASCADE,
    delivery_id text NOT NULL,
    received_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (project, delivery_id)
);
