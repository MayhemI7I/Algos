package main

func mergeSort(arr []int) []int{
	if len(arr) == 1 {
		return arr
	}
	left := arr[:len(arr)/2]
	right := arr[len(arr)/2:]

	leftarr := mergeSort(left)
	rightarr := mergeSort(right)

	result:= merge(leftarr,rightarr)
	return result
	
}

func merge(l,r []int) []int{
	result := make([]int, 0)
	li,ri := 0,0 
	for li < len(l) && ri <len(r){
		if l[li] <= r[ri]{
			result = append(result,l[li])
			li++
		} else {
			result = append(result, r[ri])
			ri ++
		}
	}
	for li < len(l){
		result = append(result, l[li])
		li++
	}
	for ri < len(r){
		result = append(result, r[ri])
		ri++

	}
	return result
	
}