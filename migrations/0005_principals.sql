-- 書いた主体 (P-0005): token が代理する人と製品、版を書いた主体。

-- on_behalf_of は代理する人の主体 (<forge>#<ユーザー ID>)、agent_product はその人の代わりに書く製品。両方あるか、両方空 (素の token)
ALTER TABLE api_tokens ADD COLUMN on_behalf_of text CHECK (on_behalf_of ~ '^(gitea|github)#[1-9][0-9]*$');
ALTER TABLE api_tokens ADD COLUMN agent_product text CHECK (agent_product IN ('claude-code', 'codex', 'other'));
ALTER TABLE api_tokens ADD CONSTRAINT api_tokens_agent CHECK ((on_behalf_of IS NULL) = (agent_product IS NULL));

-- principal は版を書いた主体の別 (kind: human・agent・token) とその値。主体を書かない版 (取り込みと、この列より前の版) は空
ALTER TABLE changesets ADD COLUMN principal jsonb CHECK (principal IS NULL OR coalesce(principal ->> 'kind', '') IN ('human', 'agent', 'token'));
