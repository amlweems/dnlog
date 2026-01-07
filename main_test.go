package main

import (
	"strings"
	"testing"
)

func TestLog(t *testing.T) {
	size := 3
	l := NewLog(size)

	if l.size != size {
		t.Errorf("expected size %d, got %d", size, l.size)
	}

	if len(l.storage) != size {
		t.Errorf("expected storage len %d, got %d", size, len(l.storage))
	}

	// Test Store
	l.Store("test1")
	l.Store("test2")

	if l.index != 2 {
		t.Errorf("expected index 2, got %d", l.index)
	}

	// Test circular buffer
	l.Store("test3")
	l.Store("test4")

	if l.index != 4 {
		t.Errorf("expected index 4, got %d", l.index)
	}

	// Check content indirectly via Do
	var contents []string
	l.Do(func(s string) {
		if s != "" {
			parts := strings.SplitN(s, " ", 3)
			if len(parts) >= 3 {
				contents = append(contents, parts[2]) // Date Time Content
			}
		}
	})

	// Since size is 3, and we stored 4 items, "test1" should be overwritten.
	// Order should be preserved in rotation logic if implemented correctly?
	// The implementation in main.go:
	// s := l.index
	// for i := 0; i < l.size; i++ {
	//    do(l.storage[(s+i)%l.size])
	// }
	// l.index is 4. size is 3.
	// i=0: (4+0)%3 = 1. storage[1] -> "test2" ?
	// storage indices:
	// 0: test4 (index 3%3=0)
	// 1: test2 (index 1%3=1)
	// 2: test3 (index 2%3=2)
	//
	// Do logic:
	// s=4.
	// i=0: (4+0)%3 = 1 -> "test2"
	// i=1: (4+1)%3 = 2 -> "test3"
	// i=2: (4+2)%3 = 0 -> "test4"
	//
	// So expected output order: test2, test3, test4.

    // Wait, let's re-verify my manual trace.
    // Store("test1") -> index 0. l.index becomes 1. storage[0] = test1
    // Store("test2") -> index 1. l.index becomes 2. storage[1] = test2
    // Store("test3") -> index 2. l.index becomes 3. storage[2] = test3
    // Store("test4") -> index 3. l.index becomes 4. storage[3%3=0] = test4

    // storage is [test4, test2, test3]

    // Do:
    // s = 4.
    // i=0: (4+0)%3 = 1 -> storage[1] = test2
    // i=1: (4+1)%3 = 2 -> storage[2] = test3
    // i=2: (4+2)%3 = 0 -> storage[0] = test4

    // So output should be test2, test3, test4.

	if len(contents) != 3 {
		t.Errorf("expected 3 items, got %d", len(contents))
	} else {
        if contents[0] != "test2" || contents[1] != "test3" || contents[2] != "test4" {
            t.Errorf("unexpected content order: %v", contents)
        }
    }

	// Test Reset
	l.Reset()
	emptyCount := 0
	for _, v := range l.storage {
		if v == "" {
			emptyCount++
		}
	}
	if emptyCount != size {
		t.Errorf("expected all empty after reset, got %d empty", emptyCount)
	}
}
