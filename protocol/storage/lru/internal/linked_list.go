package internal

import (
	"errors"
	"fmt"
	"memcached/protocol/entries"
)

//we lrucache will take a function to properly handle concrete types stored in the internal buffer
//it will look very similar to the slices package

type EntryChecker func(entry entries.AbstractEntry) bool

type Node struct {
	Prev *Node
	Next *Node

	Value *entries.SetEntry
}

type LinkedList struct {
	Head *Node
	Tail *Node
	Cap  int
	Len  int
}

func LinkedListContains(list *LinkedList, key string) bool {
	curNode := list.Head.Next

	for curNode != nil {

		if curNode.Value.Key == key {
			return true
		}

		curNode = curNode.Next
	}

	return false
}

func NewLinkedList(size int) *LinkedList {
	cache := new(LinkedList)

	cache.Head = &Node{}
	cache.Tail = &Node{}

	cache.Head.Next = cache.Tail
	cache.Tail.Prev = cache.Head

	cache.Cap = size
	cache.Len = 0

	return cache
}

func (l *LinkedList) Set(newInsertion *entries.SetEntry) (*Node, error) {

	newNode := &Node{
		Value: newInsertion,
	}

	if l.Len != l.Cap {
		orignalNext := l.Head.Next
		l.Head.Next = newNode
		newNode.Prev = l.Head

		newNode.Next = orignalNext
		orignalNext.Prev = newNode

		l.Len++

		return newNode, nil
	}

	oldestNode := l.Tail.Prev

	oldestNode.Prev.Next = l.Tail
	l.Tail.Prev = oldestNode.Prev

	oldestNode.Next = nil
	oldestNode.Prev = nil
	oldestNode.Value = newInsertion

	return newNode, nil
}

func (l *LinkedList) GetNodeByFunc(callback EntryChecker) (*Node, error) {
	curNode := l.Head.Next

	for curNode != nil {

		if callback(curNode.Value) {
			return curNode, nil
		}
		curNode = curNode.Next

	}

	return nil, errors.New("LinkedList.GetNodeByFunc: could not find node in list")
}

func (l *LinkedList) GetByFunc(callback EntryChecker) (*entries.SetEntry, error) {

	curNode := l.Head.Next

	for curNode != nil {

		if callback(curNode.Value) {
			return curNode.Value, nil
		}

		curNode = curNode.Next
	}

	return new(entries.SetEntry), errors.New("LinkedList.Get: could not find value in list")
}

func (l *LinkedList) Delete(checker EntryChecker) error {

	curNode := l.Head.Next // this is the actual first element
	nodeOk := false

	for curNode != nil {

		if checker(curNode.Value) {
			nodeOk = true
			break
		}

		curNode = curNode.Next
	}

	if !nodeOk {
		return errors.New("LinkedList.Get: element does not exist in array")
	}

	curNode.Prev.Next = curNode.Next
	curNode.Next.Prev = curNode.Prev

	l.Len--
	return nil
}

func (l *LinkedList) Push(target *Node) error {
	if target == nil {
		return errors.New("cannot move a nil node")
	}

	// --- NEW LOGIC: Handle wrap-around case ---
	if target == l.Head {

		oldHead := l.Head
		newHead := l.Head.Next
		oldTail := l.Tail

		l.Head = newHead
		newHead.Prev = nil

		l.Tail = oldHead
		oldHead.Prev = oldTail
		oldHead.Next = nil
		oldTail.Next = oldHead

		return nil
	}

	prevNode := target.Prev
	nodeBeforePrev := prevNode.Prev
	nextNode := target.Next

	target.Prev = nodeBeforePrev
	if nodeBeforePrev != nil {
		nodeBeforePrev.Next = target
	}

	target.Next = prevNode
	prevNode.Prev = target

	prevNode.Next = nextNode
	if nextNode != nil {
		nextNode.Prev = prevNode
	}

	if l.Head == prevNode {
		l.Head = target
	}
	if l.Tail == target {
		l.Tail = prevNode
	}

	return nil
}

func (l *LinkedList) Repr() string {
	if l.Len == 0 {
		println("[] (Length: 0, Capacity: " + fmt.Sprint(l.Cap) + ")")
	}

	s := "["

	currentNode := l.Head.Next

	for currentNode != l.Tail {

		s += fmt.Sprintf("%v", currentNode.Value.Key)
		if currentNode.Next != l.Tail {
			s += ", "
		}

		currentNode = currentNode.Next
	}

	s += "] (Length: " + fmt.Sprint(l.Len) + ", Capacity: " + fmt.Sprint(l.Cap) + ")"

	return s
}

func (l *LinkedList) String() {
	fmt.Println(l.Repr())
}
