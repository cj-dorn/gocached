package commands

import (
	"memcached/consts"
	"memcached/protocol/entries"
	"memcached/protocol/storage/lru"
)

func AddHandler(entry entries.AbstractEntry, db *lru.Cache) (string, error) {

	if db.KeyExists(entry.GetKey()) {
		return consts.ALREADY_STORED, nil
	}

	setRequest := entry.(entries.SetEntry)

	err := db.Add(&setRequest)
	if err != nil {
		return consts.ALREADY_STORED, err
	}

	return consts.STORED, nil
}

func DeleteHandler(deleteQuery entries.AbstractEntry, db *lru.Cache) (string, error) {

	deleteRequest := deleteQuery.(entries.DeleteEntry)
	if !db.KeyExists(deleteRequest.Key) {
		return consts.NOT_STORED, nil
	}

	if err := db.Delete(deleteRequest.Key); err != nil {
		return consts.CreateResponseMessage(consts.SERVER_ERROR, err.Error()), err
	}

	return consts.CLIENT_SUCCESS, nil
}

func SetHandler(entry entries.AbstractEntry, db *lru.Cache) (string, error) {

	setRequest := entry.(entries.SetEntry)

	err := db.Add(&setRequest)
	if err != nil {
		return consts.CreateResponseMessage(consts.SERVER_ERROR, err.Error()), nil
	}

	return consts.STORED, nil

}

func GetHandler(entry entries.AbstractEntry, db *lru.Cache) (string, error) {

	foundEntry, err := db.Get(entry.GetKey())
	if err != nil {
		return consts.NOT_STORED, err
	}

	return consts.MakeValueResponse(string(foundEntry.Value)), nil
}

// IncrHandler did i win the slowest addition challenge? its beautiful this will change
func IncrHandler(entry entries.AbstractEntry, db *lru.Cache) (string, error) {

	return consts.CLIENT_SUCCESS, nil
}
