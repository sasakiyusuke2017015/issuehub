//go:build race

package store

// raceEnabled は -race のビルドか。-race は数倍から 20 倍ほど遅いので、時間の上限の照らしは -race では行わない
// (速さは -race なしの検査で確かめる)。
const raceEnabled = true
