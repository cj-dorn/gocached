package lru

import (
	"errors"
	"fmt"
	"memcached/protocol/entries"
	"memcached/protocol/storage/lru/internal"
	"time"
)

// in cache two types of ttls are used
// one which is the max ttl and entry.Ttl
type Cache struct {
	Bucket *internal.LinkedList
	items  map[string]*CacheMetadata
	maxTtl time.Duration
}

// public facing method to allow caller to check for a specified key
func (c *Cache) KeyExists(key string) bool {
	_, ok := c.items[key]

	return ok
}

func (c *Cache) Add(entry *entries.SetEntry) error {

	if _, ok := c.items[entry.Key]; ok {
		return errors.New("Cache.Add: key already exists")
	}

	if entry.GetTtl() > c.maxTtl {
		return errors.New("Cache.Add: ttl exceeds max limit")
	}

	node, err := c.Bucket.Set(entry)
	if err != nil {
		return err
	}

	c.items[entry.Key] = &CacheMetadata{
		Node:       node,
		InsertedAT: time.Now(),
		EntryTtl:   entry.GetTtl(),
	}

	return nil
}

func (c *Cache) Get(key string) (*entries.SetEntry, error) {
	item, exists := c.items[key]
	if !exists {
		return nil, fmt.Errorf("Cache.Get: invalid key: %s was provided", key)

	}

	if item.IsExpired() {
		delete(c.items, key)
		err := c.Bucket.Delete(func(entry entries.AbstractEntry) bool {
			return entry.GetKey() == key
		})

		if err != nil {
			return nil, err
		}

		return nil, errors.New("Cache.Get: entry has expired exist")
	}

	node, err := c.Bucket.GetNodeByFunc(func(entry entries.AbstractEntry) bool {

		return entry.GetKey() == key
	})

	if err != nil {
		return nil, err
	}

	err = c.Bucket.Push(node)
	if err != nil {
		return nil, err
	}

	return item.Node.Value, nil
}

func (c *Cache) Delete(key string) error {

	if _, ok := c.items[key]; !ok {
		return errors.New("Cache.Delete: invalid key provided")
	}

	delete(c.items, key)

	err := c.Bucket.Delete(func(entry entries.AbstractEntry) bool {
		return entry.GetKey() == key
	})

	return err
}

func NewCache(len int, maxTtl time.Duration) Cache {
	return Cache{
		Bucket: internal.NewLinkedList(len),
		items:  make(map[string]*CacheMetadata),
		maxTtl: maxTtl,
	}
}
