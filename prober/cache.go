package prober

import (
	"fmt"
	"maps"
	"net/url"
	"sync"
	"time"

	"github.com/ricoberger/script_exporter/config"
)

var cache map[string]cacheEntry
var cacheLock = sync.RWMutex{}

type cacheEntry struct {
	cacheTime time.Time
	result    scriptResult
}

// getCacheKey returns the key for a script and the query parameters of a probe.
// All parameters are part of the key, because they are passed to the script as
// environment variables, also when they are not used as arguments.
func getCacheKey(script *config.Script, params url.Values) string {
	keyParams := maps.Clone(params)
	delete(keyParams, "script")
	return fmt.Sprintf("%s--%s", script.Name, keyParams.Encode())
}

func getCacheResult(script *config.Script, params url.Values, useExpiredCache bool) *scriptResult {
	cacheLock.RLock()
	defer cacheLock.RUnlock()

	if script.Cache.Duration == nil {
		return nil
	}

	if entry, ok := cache[getCacheKey(script, params)]; ok {
		if entry.cacheTime.Add(time.Duration(*script.Cache.Duration*float64(time.Second))).After(time.Now()) || useExpiredCache {
			return &entry.result
		}
	}

	return nil
}

func setCacheResult(script *config.Script, params url.Values, result scriptResult) {
	cacheLock.Lock()
	defer cacheLock.Unlock()

	if script.Cache.Duration == nil {
		return
	}

	if cache == nil {
		cache = make(map[string]cacheEntry)
	}

	cache[getCacheKey(script, params)] = cacheEntry{
		cacheTime: time.Now(),
		result:    result,
	}
}
