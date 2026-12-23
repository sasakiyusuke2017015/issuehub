-- 道具の棚 (P-0005): 道具 (tool・T) と構成 (kit・K) の記録の種類と番号、文書から導く表。
-- 道具と構成はプロジェクト tools にだけ置く (書き込みの検査と、この制約の両方で持つ)。

ALTER TABLE number_counters DROP CONSTRAINT number_counters_prefix_check;
ALTER TABLE number_counters ADD CONSTRAINT number_counters_prefix_check CHECK (prefix IN ('P', 'R', 'I', 'A', 'F', 'N', 'T', 'K'));
INSERT INTO number_counters (project, prefix, next)
    SELECT p.id, c.prefix, 1 FROM projects p CROSS JOIN (VALUES ('T'), ('K')) AS c (prefix);

ALTER TABLE records DROP CONSTRAINT records_kind_check;
ALTER TABLE records ADD CONSTRAINT records_kind_check CHECK (kind IN ('plan', 'review', 'issue', 'audit', 'flow', 'ledger', 'note', 'tool', 'kit'));
ALTER TABLE records ADD CONSTRAINT records_catalog_project CHECK (kind NOT IN ('tool', 'kit') OR project = 'tools');

-- ── 導出した表 (今の改訂から作り直せる) ──

CREATE TABLE tool_files (
    project          text NOT NULL,
    record_id        text NOT NULL,
    ord              integer NOT NULL,
    path             text NOT NULL,
    sha256           text NOT NULL CHECK (sha256 ~ '^[0-9a-f]{64}$'),
    PRIMARY KEY (project, record_id, ord),
    FOREIGN KEY (project, record_id) REFERENCES records (project, id) ON DELETE CASCADE
);

CREATE TABLE tool_vars (
    project   text NOT NULL,
    record_id text NOT NULL,
    ord       integer NOT NULL,
    name      text NOT NULL,
    meaning   text NOT NULL,
    example   text NOT NULL,
    PRIMARY KEY (project, record_id, ord),
    FOREIGN KEY (project, record_id) REFERENCES records (project, id) ON DELETE CASCADE
);

CREATE TABLE tool_deps (
    project   text NOT NULL,
    record_id text NOT NULL,
    ord       integer NOT NULL,
    kind      text NOT NULL,
    target    text NOT NULL,
    note      text NOT NULL,
    PRIMARY KEY (project, record_id, ord),
    FOREIGN KEY (project, record_id) REFERENCES records (project, id) ON DELETE CASCADE
);

CREATE TABLE kit_rows (
    project   text NOT NULL,
    record_id text NOT NULL,
    ord       integer NOT NULL,
    tool      text NOT NULL,
    revision  integer NOT NULL,
    added     text NOT NULL,
    note      text NOT NULL,
    PRIMARY KEY (project, record_id, ord),
    FOREIGN KEY (project, record_id) REFERENCES records (project, id) ON DELETE CASCADE
);
CREATE INDEX kit_rows_tool ON kit_rows (project, tool);

CREATE TABLE kit_values (
    project   text NOT NULL,
    record_id text NOT NULL,
    ord       integer NOT NULL,
    name      text NOT NULL,
    value     text NOT NULL,
    PRIMARY KEY (project, record_id, ord),
    FOREIGN KEY (project, record_id) REFERENCES records (project, id) ON DELETE CASCADE
);
