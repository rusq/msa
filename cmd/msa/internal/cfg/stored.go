package cfg

import "sync"

// stored holds the config parsed from a host stored config if it is present.
// stored configuration is loaded from ~/.msarc TODO: add config management (i.e. .config dir)
var stored = map[string]string{}
var mu sync.Mutex

// Get gets the stored configuration value.
func Get(key string) (string, bool) {
	mu.Lock()
	defer mu.Unlock()
	v, ok := stored[key]
	return v, ok
}
