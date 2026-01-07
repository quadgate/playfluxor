package eventloop

import (
	"hash/fnv"
)

// KeyExtractor extracts a routing key from event headers
type KeyExtractor func(headers map[string]string, address string, body interface{}) string

// DefaultKeyExtractor extracts key from headers with fallback chain
func DefaultKeyExtractor(headers map[string]string, address string, body interface{}) string {
	if headers == nil {
		return ""
	}

	// Priority order: X-Route-Key > X-User-ID > X-Session-ID > X-Request-ID
	keyOrder := []string{
		"X-Route-Key",
		"X-User-ID",
		"X-Session-ID",
		"X-Request-ID",
	}

	for _, key := range keyOrder {
		if val, ok := headers[key]; ok && val != "" {
			return val
		}
	}

	return ""
}

// HashKey hashes a key string to an integer
// Uses FNV-1a hash for fast, good distribution
func HashKey(key string) uint32 {
	if key == "" {
		return 0
	}
	h := fnv.New32a()
	h.Write([]byte(key))
	return h.Sum32()
}

// RouteKey routes a key to a loop index using consistent hashing
func RouteKey(key string, numLoops int) int {
	if numLoops <= 0 {
		return 0
	}
	if key == "" {
		return 0 // Fallback to first loop if no key
	}
	hash := HashKey(key)
	return int(hash % uint32(numLoops))
}

// ExtractRouteKey extracts routing key from event using extractor
func ExtractRouteKey(event *Event, extractor KeyExtractor) string {
	if extractor == nil {
		extractor = DefaultKeyExtractor
	}
	return extractor(event.Headers, event.Address, event.Body)
}

// ValidateKey validates that a key is not empty (for fail-fast)
func ValidateKey(key string) error {
	if key == "" {
		return &EventLoopError{
			Code:    "INVALID_KEY",
			Message: "routing key cannot be empty (use fallback extractor if key is optional)",
		}
	}
	return nil
}

