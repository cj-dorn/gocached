package entries

import (
	"memcached/consts"
	"memcached/protocol/internal/utils"
	"time"
)

type DeleteEntry struct {
	Key     string
	NoReply bool
}

func (d DeleteEntry) GetTtl() time.Duration {
	return 0
}

func (d DeleteEntry) Tag() string {
	return consts.DELETE_TYPE
}

func (d DeleteEntry) GetKey() string {
	return d.Key
}

func (d DeleteEntry) Parse(raw string) (AbstractEntry, error) {
	arguments, _, err := utils.NormalizeArgs(raw)
	if err != nil {
		return nil, err
	}

	key := arguments[1]
	parsedEntry := DeleteEntry{
		Key: key,
	}

	if len(arguments) == 3 {
		parsedEntry.NoReply = (arguments[3] == "noreply")
	}

	return parsedEntry, nil

}
