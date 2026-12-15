package store

// SetAfterFrozenCheckForTest は、ほかのパッケージの試験 (MCP の書き込みと freeze の競り合い) が、凍結の判定の直後に書き込みを
// 止めるためのもの。nil で外す。試験の外から呼ばない。
func SetAfterFrozenCheckForTest(f func(project string)) { afterFrozenCheck = f }

// SetWebhookHookForTest は、ほかのパッケージの試験 (webhook の配信と drop の競り合い) が、署名を確かめた配信の ID を入れる前に
// 止めるためのもの。nil で外す。試験の外から呼ばない。
func SetWebhookHookForTest(f func(project string)) { webhookHook = f }
