package core

import (
	"reflect"
	"sync"
	"unsafe"
)

// deepCopy は v を、slice・map・ポインタ (と、その先) まで全部写した値。覚えた読みの結果を外へ出すときに使い、
// 呼び手が返した値を書き換えても覚えた値に届かないようにする。文字列は書き換えられないので写さない。
// 読みの結果の型は文字列・数・真偽・slice・map・ポインタ・構造体だけでできている (関数・チャネルは持たない)。
// 1 つの値の中で同じポインタを 2 か所から指していれば、写しでも同じ 1 つを指す。
func deepCopy[T any](v T) T {
	var out T
	c := copier{seen: map[seenKey]reflect.Value{}}
	c.copy(reflect.ValueOf(&out).Elem(), reflect.ValueOf(&v).Elem())
	return out
}

type seenKey struct {
	p unsafe.Pointer
	t reflect.Type
}

type copier struct{ seen map[seenKey]reflect.Value }

// plainTypes は写す必要の無い型 (中に slice・map・ポインタ・interface を持たない型) を覚える。
var plainTypes sync.Map // reflect.Type → bool

func isPlain(t reflect.Type) bool {
	if v, ok := plainTypes.Load(t); ok {
		return v.(bool)
	}
	plain := true
	switch t.Kind() {
	case reflect.Pointer, reflect.Slice, reflect.Map, reflect.Interface, reflect.Func, reflect.Chan, reflect.UnsafePointer:
		plain = false
	case reflect.Array:
		plain = isPlain(t.Elem())
	case reflect.Struct:
		for i := range t.NumField() {
			if !isPlain(t.Field(i).Type) {
				plain = false
				break
			}
		}
	}
	plainTypes.Store(t, plain)
	return plain
}

// open は、書き出さない欄から取り出した値も読み書きできる値にする (v は番地のある値)。
func open(v reflect.Value) reflect.Value {
	return reflect.NewAt(v.Type(), unsafe.Pointer(v.UnsafeAddr())).Elem()
}

// copy は src を dst に写す。dst と src は番地のある値。
func (c copier) copy(dst, src reflect.Value) {
	dst, src = open(dst), open(src)
	t := src.Type()
	if isPlain(t) {
		dst.Set(src)
		return
	}
	switch t.Kind() {
	case reflect.Pointer:
		if src.IsNil() {
			return
		}
		key := seenKey{src.UnsafePointer(), t}
		if p, ok := c.seen[key]; ok {
			dst.Set(p)
			return
		}
		p := reflect.New(t.Elem())
		c.seen[key] = p
		c.copy(p.Elem(), src.Elem())
		dst.Set(p)
	case reflect.Slice:
		if src.IsNil() {
			return
		}
		s := reflect.MakeSlice(t, src.Len(), src.Len())
		if isPlain(t.Elem()) {
			reflect.Copy(s, src)
		} else {
			for i := range src.Len() {
				c.copy(s.Index(i), src.Index(i))
			}
		}
		dst.Set(s)
	case reflect.Map:
		if src.IsNil() {
			return
		}
		m := reflect.MakeMapWithSize(t, src.Len())
		it := src.MapRange()
		for it.Next() {
			k := reflect.New(t.Key()).Elem()
			k.Set(it.Key())
			kc := reflect.New(t.Key()).Elem()
			c.copy(kc, k)
			val := reflect.New(t.Elem()).Elem()
			val.Set(it.Value())
			vc := reflect.New(t.Elem()).Elem()
			c.copy(vc, val)
			m.SetMapIndex(kc, vc)
		}
		dst.Set(m)
	case reflect.Interface:
		if src.IsNil() {
			return
		}
		e := reflect.New(src.Elem().Type()).Elem()
		e.Set(src.Elem())
		ec := reflect.New(e.Type()).Elem()
		c.copy(ec, e)
		dst.Set(ec)
	case reflect.Array:
		for i := range src.Len() {
			c.copy(dst.Index(i), src.Index(i))
		}
	case reflect.Struct:
		for i := range src.NumField() {
			c.copy(dst.Field(i), src.Field(i))
		}
	default:
		// 関数・チャネルは読みの結果に無い。来たら同じものを指す (写せない)
		dst.Set(src)
	}
}
