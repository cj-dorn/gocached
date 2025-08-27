package entries

import (
	"memcached/consts"
	"memcached/protocol/internal/utils"
	"time"
)

type GetEntry struct {
	Key     string
	Value   []byte
	NoReply bool
}

func (g GetEntry) GetTtl() time.Duration {
	return 0
}

func (g GetEntry) Tag() string {
	return consts.GET_TYPE
}

func (g GetEntry) GetKey() string {
	return g.Key
}

func (g GetEntry) Parse(raw string) (AbstractEntry, error) {
	arguments, _, err := utils.NormalizeArgs(raw)
	if err != nil {
		return nil, err
	}

	return GetEntry{
		Key:   arguments[1],
		Value: []byte(""),
	}, nil

}
