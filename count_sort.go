package main
func countSort(arr []int) []int{
	result := make([]int,len(arr))

	if len(arr) == 0{
		return result
	}
	max := MaxNum(arr)
	count := CountNum(arr,max)
	cum :=CumAmount(count)
	for i := len(arr)-1; i >=0 ; i--{
		cum[arr[i]]--
		result[cum[arr[i]]] = arr[i]
	}
	return result


}
//MaxNum Search Maksimum didgit in array
func MaxNum(arr []int) int{
	max := arr[0]
	for _, num := range arr{
		if num > max{
			max = num
		}
	}
	return  max
}

func CumAmount(arr []int) []int{
	for i := 1; i < len(arr); i++{
		arr[i]= arr[i]+ arr[i-1]
	}
	return arr

}

func CountNum(originArr []int, max int) []int{
	count := make([]int, max + 1)
	for _,num := range originArr{
		count[num]++
	}
	return count
}