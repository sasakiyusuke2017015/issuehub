package core

// SetCountWorkForTest は、ほかのパッケージの試験 (改訂の候補を 1 つの要求で何件も作るときの読み) が、中核の手間を数えるためのもの。
// nil で外す。試験の外から呼ばない。
func SetCountWorkForTest(f func(kind string)) { countWork = f }
