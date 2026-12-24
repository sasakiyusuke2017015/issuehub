package store

// SetAfterFrozenCheckForTest は、ほかのパッケージの試験 (MCP の書き込みと freeze の競り合い) が、凍結の判定の直後に書き込みを
// 止めるためのもの。nil で外す。試験の外から呼ばない。
func SetAfterFrozenCheckForTest(f func(project string)) { afterFrozenCheck = f }

// SetWebhookHookForTest は、ほかのパッケージの試験 (webhook の配信と drop の競り合い) が、署名を確かめた配信の ID を入れる前に
// 止めるためのもの。nil で外す。試験の外から呼ばない。
func SetWebhookHookForTest(f func(project string)) { webhookHook = f }

// SetBetweenReadsForTest は、ほかのパッケージの試験 (/pins と候補の取得の、読みと書き込みの競り合い) が、1 つ目と 2 つ目の読みの間に
// 止めるためのもの。nil で外す。試験の外から呼ばない。
func SetBetweenReadsForTest(f func(id string)) { betweenReads = f }
