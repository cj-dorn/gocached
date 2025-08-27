package entries

import (
	"errors"
	"memcached/consts"
	"memcached/protocol/internal/utils"
	"strconv"
	"time"
)

const INCR_ARGC int = 2

type IncrEntry struct {
	Key       string
	IncrValue int
}

func (i IncrEntry) Tag() string {
	return consts.INC_TYPE
}

func (i IncrEntry) GetTtl() time.Duration {
	return 0
}

func (i IncrEntry) GetKey() string {
	return i.Key
}

func (i IncrEntry) Parse(raw string) (AbstractEntry, error) {
	arguments, argc, err := utils.NormalizeArgs(raw)
	if err != nil {
		return nil, err
	}

	if argc < INCR_ARGC {
		return nil, errors.New("invalid argument count")
	}

	key := arguments[0]
	incrementAmount, err := strconv.Atoi(arguments[1])
	if err != nil {
		return nil, err
	}

	return IncrEntry{
		Key:       key,
		IncrValue: incrementAmount,
	}, nil
}
