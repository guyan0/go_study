package main

import (
	"fmt"
	"sort"
)

func main() {
	//排序混乱的数组
	var ints = []int{3, 1, 4, 1, 5, 9, 2, 6, 5, 3, 5}
	sort.Ints(ints)
	fmt.Println(ints)
	sort.Sort(sort.Reverse(sort.IntSlice(ints)))
}
