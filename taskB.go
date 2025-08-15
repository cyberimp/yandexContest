package main

import (
	"fmt"
	"sort"
	"strings"
)

func taskB() {
	s := openStdin()
	n := s.readInt()
	dict := make([]string, 0, n)
	q := s.readInt()
	var cur string
	for i := 0; i < n; i++ {
		cur = s.readString()
		dict = append(dict, cur)
	}
	var k, found int
	var p string
	for i := 0; i < q; i++ {
		k = s.readInt()
		p = s.readString()

		found = sort.Search(len(dict), func(i int) bool { return dict[i] >= p })
		if found+k <= len(dict) && strings.HasPrefix(dict[found+k-1], p) {
			fmt.Println(found + k)
		} else {
			fmt.Println(-1)
		}

	}
}
