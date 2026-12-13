//go:build !unix

package main

// openNonblock は unix の O_NONBLOCK に当たる旗 (unix の外では開くときに書き手を待つ FIFO が無いので足さない)。
const openNonblock = 0
