package cache

import (
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Cache provides MD5-based file caching for LLM responses.
type Cache struct {
	maxFiles  int
	cachePath string
}

// New creates a new Cache instance with the specified maximum file count and cache directory path.
func New(maxFiles int, cachePath string) *Cache {
	return &Cache{
		maxFiles:  maxFiles,
		cachePath: cachePath,
	}
}

// Get retrieves a cached value by key. Returns the value and true if found, empty string and false otherwise.
func (c *Cache) Get(key string) (string, bool) {
	filePath := filepath.Join(c.cachePath, key)
	data, err := os.ReadFile(filePath)
	if err != nil {
		return "", false
	}
	return string(data), true
}

// Set stores a value in the cache with the given key. Evicts the oldest entry if maxFiles is exceeded.
// Skips caching if the value contains the "@FunctionCall" marker.
func (c *Cache) Set(key string, value string) error {
	// Skip if contains function call marker
	if strings.Contains(value, "@FunctionCall") {
		return nil
	}

	// Create directory if missing
	if err := os.MkdirAll(c.cachePath, 0755); err != nil {
		return err
	}

	// Check count and evict if needed
	files, _ := c.getCacheFiles()
	if len(files) >= c.maxFiles {
		if err := c.deleteOldest(); err != nil {
			return err
		}
	}

	// Write file
	filePath := filepath.Join(c.cachePath, key)
	return os.WriteFile(filePath, []byte(value), 0644)
}

// GenerateKey creates an MD5 hash from the provided arguments for use as a cache key.
func (c *Cache) GenerateKey(args ...interface{}) string {
	data, _ := json.Marshal(args)
	hash := md5.Sum(data)
	return hex.EncodeToString(hash[:])
}

// deleteOldest removes the oldest cache file based on modification time.
func (c *Cache) deleteOldest() error {
	files, err := c.getCacheFiles()
	if err != nil || len(files) == 0 {
		return err
	}

	// Files are sorted by mod time (oldest first)
	oldestFile := files[0]
	filePath := filepath.Join(c.cachePath, oldestFile.Name())
	return os.Remove(filePath)
}

// getCacheFiles returns all cache files sorted by modification time (oldest first).
func (c *Cache) getCacheFiles() ([]os.FileInfo, error) {
	entries, err := os.ReadDir(c.cachePath)
	if err != nil {
		return nil, err
	}

	var files []os.FileInfo
	for _, entry := range entries {
		info, err := entry.Info()
		if err == nil {
			files = append(files, info)
		}
	}

	// Sort by modification time (oldest first)
	sort.Slice(files, func(i, j int) bool {
		return files[i].ModTime().Before(files[j].ModTime())
	})

	return files, nil
}

// Clear deletes all cache files from the cache directory.
func (c *Cache) Clear() error {
	files, err := c.getCacheFiles()
	if err != nil {
		return err
	}

	for _, file := range files {
		filePath := filepath.Join(c.cachePath, file.Name())
		if err := os.Remove(filePath); err != nil {
			return err
		}
	}

	return nil
}
