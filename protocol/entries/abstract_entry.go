package entries

import "time"

/*

to achieve this syntax all we have to do is remove the catch all Entry struct and replace it with multiple command specific entries
this way we can just implement AbstractEntry this  gives CommandHandler.Invoke the possibility to pass any number of arguments while preserving the underlying type for easy
use by handlers as seen below

func SetHandler(commandType string, entry *protocol.AbstractEntry, db database) (string, error) {
	if (commandType != entry.Tag()) {
		return "", errors.New("tag mismatch!!")
	}

	SetCommand := entry.(SetEntry)



}

*/

type AbstractEntry interface {
	Tag() string

	GetKey() string
	GetTtl() time.Duration //returns 0 for no ttl

	Parse(raw string) (AbstractEntry, error)
}
