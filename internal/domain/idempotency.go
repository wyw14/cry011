package domain

import "strings"

func IdempotencyScope(stationID, actorID, operation, key string) string {
	return strings.TrimSpace(key)
}
