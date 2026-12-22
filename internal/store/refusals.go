package store

// issuehub が返す 503 は、ここの関数が作るものだけ。どれも記録を書かずに断った誤りで、コマンドはこれを
// 「入れる前に断られた」と見分けて同じ opId で送り直す (internal/api の IsRefusal)。503 を返す経路を足すときは、
// ここに足して Refusals に並べる (internal/api の試験が、store の 503 がすべてここから作られることを確かめる)。

func writeShuttingDown() *Error {
	return &Error{Status: 503, Code: "shutting_down", Message: "サーバが止まるところなので書き込みを受けない (少し待って送り直す)"}
}

func readShuttingDown() *Error {
	return &Error{Status: 503, Code: "shutting_down", Message: "サーバが止まるところなので、全部の記録から導く読み取りを始めない (少し待って送り直す)"}
}

func deadlocked() *Error {
	return &Error{Status: 503, Code: "deadlock", Message: "書き込みがデッドロックで落ちた (送り直してよい)"}
}

// Refusals は issuehub が返す 503 の誤りのすべて (どれも記録を書いていない)。
func Refusals() []*Error {
	return []*Error{writeShuttingDown(), readShuttingDown(), deadlocked()}
}
