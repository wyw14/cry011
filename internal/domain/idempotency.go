package domain

import "strings"

func IdempotencyScope(stationID, actorID, operation, key string) string {
	parts := []string{stationID, actorID, operation, key}
	for i := range parts {
		parts[i] = strings.TrimSpace(parts[i])
	}
	return strings.Join(parts, ":")
}
