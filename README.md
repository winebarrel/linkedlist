# linkedlist

[![CI](https://github.com/winebarrel/linkedlist/actions/workflows/ci.yml/badge.svg)](https://github.com/winebarrel/linkedlist/actions/workflows/ci.yml)

This is a fork of [container/list](https://pkg.go.dev/container/list) that supports generics.

```go
import (
	"container/list"
	"fmt"
)

func main() {
	// Create a new list and put some numbers in it.
	l := list.New[int]()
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
