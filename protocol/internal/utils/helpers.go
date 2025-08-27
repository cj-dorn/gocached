package utils

import (
	"strings"
)

// NormalizeArgs returns slice containing each argument from a raw memcached query.
// The second argument denotes command amount not considering the CommandType
func NormalizeArgs(raw string) ([]string, int, error) {

	cleanedMessage := strings.ReplaceAll(raw, "\r\n", "")

	splitMessage := strings.Split(cleanedMessage, " ")
	ArgBuffer := make([]string, 250)

	BufferWriteIndex := 0

	for _, arg := range splitMessage {
		if arg == " " || arg == "" {
			continue
		}

		ArgBuffer[BufferWriteIndex] = arg
		if BufferWriteIndex > cap(ArgBuffer) {
			break
		}

		BufferWriteIndex++

	}

	//removes commandType from count
	return ArgBuffer[:BufferWriteIndex], BufferWriteIndex - 1, nil
}
