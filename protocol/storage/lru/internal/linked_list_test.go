package internal

import (
	"fmt"
	"memcached/protocol/entries"
	"strconv"
	"testing"
)

func TestGetNodeByFunc(t *testing.T) {
	cache := NewLinkedList(5)

	for i := 0; i < 5; i++ {

		cache.Set(&entries.SetEntry{
			Key:   fmt.Sprintf("%d", i),
			Value: []byte(fmt.Sprintf("%d", i*2)),
		})
	}

	node, err := cache.GetNodeByFunc(func(entry entries.AbstractEntry) bool {
		return entry.GetKey() == "2"
	})

	if err != nil {
		t.Log(err)
	}

	if node.Value.Key != "2" {

		t.Logf("key mismatch")
	}

}

func TestLinkedListSet(t *testing.T) {
	cache := NewLinkedList(5)

	_, err := cache.Set(&entries.SetEntry{
		Key:   "test",
		Value: []byte("ass"),
	})

	if err != nil {
		t.Log(err)
	}

	if cache.Len == 0 {
		t.FailNow()
		t.Log("write did not suceed")
	}
}

func TestPush(t *testing.T) {
	cache := NewLinkedList(5)

	for i := 0; i < cache.Cap; i++ {
		_, err := cache.Set(&entries.SetEntry{
			Key:   strconv.FormatInt(int64(i), 10),
			Value: []byte(strconv.FormatInt(int64(i*2), 10)),
		})

		if err != nil {
			t.Fatal(err)
		}
	}

	node, err := cache.GetNodeByFunc(func(entry entries.AbstractEntry) bool {
		return entry.GetKey() == "0"
	})

	if err != nil {
		t.Fatal(err)
	}

	cache.Push(node)

	cache.String()
}
