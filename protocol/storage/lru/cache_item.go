package lru

import (
	"memcached/protocol/entries"
	"memcached/protocol/storage/lru/internal"
	"time"
)

type CacheMetadata struct {
	Node       *internal.Node
	InsertedAT time.Time
	EntryTtl   time.Duration
}

func (c *CacheMetadata) IsExpired() bool {

	if int(c.EntryTtl) == 0 {
		return false
	}

	expTime := c.InsertedAT.Add(c.EntryTtl).Unix()
	return time.Now().Unix() >= expTime
}

func (c *CacheMetadata) Value() entries.AbstractEntry {
	return c.Node.Value
}
