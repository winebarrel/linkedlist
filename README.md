# linkedlist

[![GitHub Tag](https://img.shields.io/github/v/tag/winebarrel/linkedlist.svg)](https://pkg.go.dev/github.com/winebarrel/linkedlist?tab=versions)
[![Go Reference](https://pkg.go.dev/badge/github.com/winebarrel/linkedlist.svg)](https://pkg.go.dev/github.com/winebarrel/linkedlist)
[![CI](https://github.com/winebarrel/linkedlist/actions/workflows/ci.yml/badge.svg)](https://github.com/winebarrel/linkedlist/actions/workflows/ci.yml)

This is a fork of [container/list](https://pkg.go.dev/container/list) that supports generics.

```go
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
}
```
