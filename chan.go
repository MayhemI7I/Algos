package main

import "sync"

type sem struct {
	ch chan struct{}
}

func NewSem(n int) *sem {
	return &sem{make(chan struct{}, n)}

}

func (s *sem) Acquire() {
	s.ch <- struct{}{}
}
func (s *sem) Release() {
	<-s.ch
}
