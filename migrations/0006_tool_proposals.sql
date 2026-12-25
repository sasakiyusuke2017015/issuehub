-- 改訂の候補 (P-0005): 道具の改訂の提案。採ると道具の新しい改訂になる。閉じた候補 (採った・断った) も消さず、番号は使い回さない。

CREATE TABLE tool_proposals (
    project           text NOT NULL REFERENCES projects (id) ON DELETE CASCADE CHECK (project = 'tools'),
    -- number は候補の ID (プロジェクトの通し番号)
    number            integer NOT NULL CHECK (number >= 1),
    tool              text NOT NULL CHECK (tool ~ '^T-([0-9]{4}|[1-9][0-9]{4,})$'),
    base_revision     integer NOT NULL CHECK (base_revision >= 1),
    -- version は候補の版 (文書か元の改訂が変わるたびに 1 進む)
    version           integer NOT NULL CHECK (version >= 1),
    body              text NOT NULL,
    -- check_result は検査の結果 (付け替えで食い違った部分の、両方の側の変更も)。checked_revision は検査したときの道具の最新の改訂
    check_result      jsonb NOT NULL,
    checked_revision  integer NOT NULL CHECK (checked_revision >= 1),
    -- unresolved は直していない印 (食い違いのある付け替えの後、人かエージェントが文書を送るまで採れない)
    unresolved        boolean NOT NULL,
    state             text NOT NULL CHECK (state IN ('open', 'accepted', 'rejected')),
    message           text NOT NULL,
    -- 主体は changesets と同じ 2 つの形 (「書いた人」の字面と、別と値) で持つ。順に、送った・最後に直した・採ったか断った主体と時刻
    created_by        text NOT NULL,
    created_principal jsonb NOT NULL CHECK (coalesce(created_principal ->> 'kind', '') IN ('human', 'agent', 'token')),
    created_at        timestamptz NOT NULL DEFAULT now(),
    updated_by        text,
    updated_principal jsonb CHECK (updated_principal IS NULL OR coalesce(updated_principal ->> 'kind', '') IN ('human', 'agent', 'token')),
    updated_at        timestamptz,
    closed_by         text,
    -- 採る・断るのは人だけ
    closed_principal  jsonb CHECK (closed_principal IS NULL OR coalesce(closed_principal ->> 'kind', '') = 'human'),
    closed_at         timestamptz,
    -- accepted_revision は採った後の道具の改訂 (改訂を足さずに採ったときは、道具の今の改訂)
    accepted_revision integer CHECK (accepted_revision >= 1),
    PRIMARY KEY (project, number),
    FOREIGN KEY (project, tool) REFERENCES records (project, id) ON DELETE CASCADE,
    CONSTRAINT tool_proposals_updated CHECK (num_nulls(updated_by, updated_principal, updated_at) IN (0, 3)),
    CONSTRAINT tool_proposals_closed CHECK (num_nulls(closed_by, closed_principal, closed_at) = CASE WHEN state = 'open' THEN 3 ELSE 0 END),
    CONSTRAINT tool_proposals_accepted CHECK ((accepted_revision IS NOT NULL) = (state = 'accepted')),
    CONSTRAINT tool_proposals_resolved CHECK (NOT (unresolved AND state = 'accepted'))
);
CREATE INDEX tool_proposals_open ON tool_proposals (project, tool) WHERE state = 'open';
