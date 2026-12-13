package store

import (
	"time"
	_ "time/tzdata" // コンテナに時刻帯の表が無くても Asia/Tokyo を読む
)

// Tokyo は記録に書く日付・時刻の時刻帯 (記録の `作成日時` は JST)。
var Tokyo = func() *time.Location {
	loc, err := time.LoadLocation("Asia/Tokyo")
	if err != nil {
		panic(err)
	}
	return loc
}()

// now は書き込みが記録に書く日付の元 (テストが差し替える)。
var now = time.Now

// today は東京の今日 (YYYY-MM-DD)。
func today() string { return now().In(Tokyo).Format("2006-01-02") }

// createdAt は記録の `作成日時` の形 (YYYY-MM-DD HH:MM JST)。
func createdAt() string { return now().In(Tokyo).Format("2006-01-02 15:04") + " JST" }
