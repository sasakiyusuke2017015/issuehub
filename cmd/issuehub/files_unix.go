//go:build unix

package main

import "syscall"

// openNonblock は置き場のファイルを読むときに開く旗に足す。開く間に FIFO に差し替えられても、書き手を待たずに開く
// (開いた物が通常のファイルでなければ読まずに止まる)。
const openNonblock = syscall.O_NONBLOCK
