package main

import (
	"fmt"
	"reflect"
)

func zip(s ...[]int) [][]int {
	
	minLen := len(s[0])
	fmt.Println(reflect.TypeOf(minLen))
	for i := 1; i < len(s); i++ {
		if len(s[i]) < minLen {
			minLen = len(s[i])
		}
	}
	result := make([][]int,0,minLen)
	for i := 0; i < minLen; i++{
		result[i] = make([]int, len(s))
		for j, sl := range s{
			result[i][j] = sl[i]
		}
		
	}
	return  result

	
}