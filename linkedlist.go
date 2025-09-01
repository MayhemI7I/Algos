package main

type Node struct {
	Data interface{}
	Next *Node
}

type linkedList struct {
	head *Node
	len  int
}

type linkedLister interface {
	Prepend()
	Put(int) error
	Get() int
	IsEmpty() bool
}

func (ll *linkedList) Prepend(data interface{}) {
	newNode := &Node{Data: data, Next: ll.head}
	ll.head = newNode
	ll.len++
}

func (ll *linkedList) Append(data interface{}) {
	newNode := &Node{Data: data, Next: nil}
	if ll.len == 0 {
		ll.head = newNode
	}
	current := ll.head
	for current.Next != nil {
		current = current.Next
	}
	current.Next = newNode
	ll.len++
}

func (ll *linkedList) Remove(data interface{}) bool {
	if ll.len == 0 {
		return false
	}
	if ll.head.Data == data {
		ll.head = ll.head.Next
		ll.len--
	}
	currentNode := ll.head
	for currentNode.Next != nil {
		if currentNode.Next.Data == data {
			currentNode.Next = currentNode.Next.Next
			return true
		}
		currentNode = currentNode.Next

	}
	return false
}

func mergeLL(a,b *Node) *Node{
	dummy := &Node{}
	tail := dummy
	for a != nil && b != nil{
		if a.Data.(int) < b.Data.(int) {
			tail.Next = a
			a = a.Next
		} else {
			tail.Next = b
			b = b.Next
		}
		tail = tail.Next
	}
	if a != nil{
		tail.Next = a
	} else {
		tail.Next = b
	}
	return dummy.Next

}

func sortMergeLL(head *Node) *Node{
	if head == nil || head.Next == nil {
		return  head
	}
	left, right := split(head)
	left = sortMergeLL(left)
	right =sortMergeLL(right)
	return  mergeLL(left, right)

}

func split(head *Node)(*Node, *Node){
	if head == nil || head.Next == nil{
		return head, nil
	}
	slow, fast := head, head.Next
	for fast != nil && fast.Next != nil{
		slow = slow.Next
		fast = fast.Next.Next
	}
	right := slow.Next
	slow.Next = nil
	return head, right
}