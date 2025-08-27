package protocol

import (
	"errors"
	"memcached/consts"
	"memcached/protocol/entries"
	"memcached/protocol/internal/utils"
	"strings"
)

// i really really hate this but it is the most straight forward way >:(
func NewEntryFromRaw(raw string) (entries.AbstractEntry, error) {
	CommandType, _, err := utils.NormalizeArgs(raw)
	if err != nil {
		return nil, err
	}

	var NewEntry entries.AbstractEntry
	var EntryError error

	switch strings.ToUpper(CommandType[0]) {
	case consts.GET_TYPE:
		value, err := entries.GetEntry{}.Parse(raw)
		EntryError = err
		NewEntry = value

	case consts.SET_TYPE:
		value, err := entries.SetEntry{}.Parse(raw)
		EntryError = err
		NewEntry = value

	case consts.DELETE_TYPE:
		value, err := entries.DeleteEntry{}.Parse(raw)
		EntryError = err
		NewEntry = value

	case consts.ADD_TYPE:
		value, err := entries.AddEntry{}.Parse(raw)
		EntryError = err
		NewEntry = value

	default:
		return nil, errors.New("invalid command type passed")
	}

	if EntryError != nil {
		return nil, EntryError
	}

	return NewEntry, nil
}
