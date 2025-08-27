package entries

import (
	"errors"
	"memcached/consts"
	"memcached/protocol/internal/utils"
	"strconv"
	"strings"
	"time"
)

const MIN_ENTRY_LEN = 4

type SetEntry struct {
	Key     string
	Value   []byte
	Flag    int32
	Exp     time.Duration
	Size    int
	NoReply bool
}

func (s SetEntry) Tag() string { return consts.SET_TYPE }

func (d SetEntry) GetTtl() time.Duration {
	return d.Exp
}

func (s SetEntry) GetKey() string {
	return s.Key
}

func (s SetEntry) Parse(raw string) (AbstractEntry, error) {

	arguments, argc, err := utils.NormalizeArgs(raw)
	if err != nil {
		return nil, err
	}

	if argc < MIN_ENTRY_LEN {
		return nil, errors.New("SetEntry.Parse: not enough arguments in query string")
	}

	key := arguments[1]
	value := arguments[2]

	flag, err := strconv.Atoi(arguments[3])
	if err != nil {
		return nil, err
	}

	exp, err := strconv.Atoi(arguments[4])
	if err != nil {
		return nil, err
	}

	valueSize, err := strconv.ParseInt(arguments[5], 10, 32)
	if err != nil {
		return nil, err
	}

	if valueSize != int64(len(value[:])) {
		return nil, errors.New("SetEntry.Parse: byte size does not match value length")
	}

	newEntry := SetEntry{
		Key:     key,
		Value:   []byte(value),
		Size:    int(valueSize),
		Flag:    int32(flag),
		Exp:     time.Duration(exp),
		NoReply: false,
	}

	if len(arguments) == 5 {
		newEntry.NoReply = strings.ToLower(arguments[5]) == "true"
	}

	return newEntry, nil

}
