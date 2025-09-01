package main

import (
	
)

func mapus(m map[int]int) <-chan map[int]int {
	c := make(chan map[int]int)
	
	for i := 0; i < 5; i++ {
		curentM := make(map[int]int)
		for key, value := range m {
			curentM[key] = int(float32(value) * 0.95)	
		}
		c <- curentM
		m = curentM
	}
	return c
}

func addList(m map[string][]string, slice []string, key string) {
	if _, ok := m[key]; !ok {
		m[key] = make([]string, 0, len(slice))
	}
	unique := make(map[string]struct{}, len(m[key]))
	for _, str := range m[key]{
			unique[str] = struct{}{}
		}
		
	
	for _, str := range slice {
		if _, ok := unique[str]; !ok {
			m[key] = append(m[key], str)
			unique[str] = struct{}{}
		} 
	}
	
}