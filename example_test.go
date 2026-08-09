// Copyright 2013 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the go-LICENSE file.
//
// This file was forked from Go's container/list package and has been
// modified to support generics.
// Modifications copyright 2026 Genki Sugawara, released under the
// BSD-style license that can be found in the LICENSE file.

package linkedlist_test

import (
	"fmt"

	"github.com/winebarrel/linkedlist"
)

func Example() {
	// Create a new list and put some numbers in it.
	l := linkedlist.New[int]()
	e4 := l.PushBack(4)
	e1 := l.PushFront(1)
	l.InsertBefore(3, e4)
	l.InsertAfter(2, e1)

	// Iterate through list and print its contents.
	for e := l.Front(); e != nil; e = e.Next() {
		fmt.Println(e.Value)
	}

	// Output:
	// 1
	// 2
	// 3
	// 4
}
