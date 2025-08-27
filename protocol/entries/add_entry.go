package entries

import "memcached/consts"

type AddEntry struct {
	SetEntry
}

func (a AddEntry) Tag() string {
	return consts.ADD_TYPE
}
