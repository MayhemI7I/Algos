package main

import (
	"math"
	"sort"
)

func exSort(arr []int, chunkSize int) []int{
	chunks := make([][]int,0)
	for i := 0; i < len(arr); i += chunkSize{
		end := i + chunkSize
		if end > len(arr){
			end = len(arr)
		}	
		chunk := arr[i:end]
		sort.Ints(chunk)
		copyChank := make([]int, len(chunk))
		copy(copyChank, chunk)
		chunks = append(chunks,copyChank)
	}

	return mergeChunks(chunks)

}

func mergeChunks(chanks [][] int) []int{
	n := 0 
	for _, chunk := range chanks{
		n += len(chunk)
	}
	result := make([]int, n)
	pointers := make([]int, len(chanks))

	for{
		minValue := math.MaxInt32
		minChank := -1
		for i, chank := range chanks{
			if pointers[i] < len(chank) && chank[pointers[i]] < minValue{
				minValue = chank[pointers[i]]
				minChank = i
			}
			
			}
        if minChank == -1 {
				break
		}
		pointers[minChank]++
		result = append(result,minValue)
	}

	return result
}
