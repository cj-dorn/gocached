package handler

import (
	"errors"
	"fmt"
	CommandHandlers "memcached/command_handler/commands"
	"memcached/consts"
	"memcached/protocol/entries"
	"memcached/protocol/storage/lru"
)

// if you do not want to return anything just pass an empty instance of ReturnType and ignore the first return result
type CommandHandler = func(entry entries.AbstractEntry, db *lru.Cache) (string, error)

type CommandCache struct {
	Registry map[string]CommandHandler
}

func (c *CommandCache) DefaultLoad() error {
	validCommands := map[string]CommandHandler{
		"ADD":    CommandHandlers.AddHandler,
		"GET":    CommandHandlers.GetHandler,
		"SET":    CommandHandlers.SetHandler,
		"DELETE": CommandHandlers.DeleteHandler,
		"INCR":   CommandHandlers.IncrHandler,
	}

	c.Registry = validCommands
	return nil
}

func (c *CommandCache) Load(CommandType string, Handler CommandHandler) error {
	if len(CommandType) == 0 {
		return errors.New("invalid command type provided: Empty string")
	}

	_, ok := c.Registry[CommandType]

	if ok {
		return errors.New("command already registered")
	}

	if Handler == nil {
		return errors.New("invalid handler provided: nil")
	}

	c.Registry[CommandType] = Handler
	return nil
}

// Invoke CommandType should be one of the constants defined in consts/messages if DefaultLoad has been used. otherwise you must track valid keys
func (c *CommandCache) Invoke(CommandType string, NewEntry entries.AbstractEntry, db *lru.Cache) (string, error) {
	if _, ok := c.Registry[CommandType]; !ok {
		return "", errors.New("command does not exist")
	}

	handler := c.Registry[CommandType]
	if handler == nil {
		return "", errors.New("invalid handler found")
	}

	if CommandType != NewEntry.Tag() {
		return "", fmt.Errorf("incorrect entry type provided needed %s got %s", consts.SET_TYPE, NewEntry.Tag())

	}

	return handler(NewEntry, db)

}
