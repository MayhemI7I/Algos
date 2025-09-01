package main

import (
	"fmt"
	"sort"
)


func main() {
	arr := []int{1, 1, 7, 5}
	arr2 := make([]int, len(arr))
	copy(arr2,arr)
	sort.Ints(arr2)
	result := mergeSort(arr)
	fmt.Print(result,arr2)

	lal := &linkedList{head: &Node{Data: 156, Next: &Node{Data: 32}}}
	resLL := sortMergeLL(lal.head)
	
    //мап
	a := make(map[string][]string)
	sl1 := []string{"a","b","c"}
	sl2 := []string{"s","b","g"}
	addList(a,sl1, "first")
	addList(a, sl2, "first")

	fmt.Print(resLL.Data,a["first"][1])

}