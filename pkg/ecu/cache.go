package ecu

import (
	"errors"

	"github.com/fluxorio/fluxor/pkg/cache"
)

// CreateCache creates a cache based on ECU configuration
func (e *ECU) CreateCache() (cache.Cache, error) {
	e.mu.RLock()
	config := e.config
	e.mu.RUnlock()

	switch config.CacheType {
	case "memory":
		return e.CreateMemoryCache(), nil
	case "redis":
		// Redis cache creation would require Redis client configuration
		// For now, return error if Redis is requested but not configured
		return nil, errors.New("Redis cache requires Redis client configuration (not yet implemented)")
	default:
		return e.CreateMemoryCache(), nil // Default to memory cache
	}
}

// CreateMemoryCache creates an in-memory cache
func (e *ECU) CreateMemoryCache() cache.Cache {
	return cache.NewMemoryCache()
}

// CreateRedisCache creates a Redis cache (requires Redis client)
// This is a placeholder - actual implementation would require Redis client configuration
func (e *ECU) CreateRedisCache(redisClient interface{}) (cache.Cache, error) {
	// TODO: Implement Redis cache creation when Redis client is available
	return nil, errors.New("Redis cache creation not yet implemented - requires Redis client")
}

