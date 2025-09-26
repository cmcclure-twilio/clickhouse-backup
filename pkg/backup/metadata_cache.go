package backup

import (
	"context"
	"sync"

	"github.com/Altinity/clickhouse-backup/v2/pkg/metadata"
)

// BackupMetadataCache provides thread-safe caching for backup metadata
type BackupMetadataCache struct {
	cache map[string]*metadata.BackupMetadata
	mutex sync.RWMutex
}

// NewBackupMetadataCache creates a new metadata cache
func NewBackupMetadataCache() *BackupMetadataCache {
	return &BackupMetadataCache{
		cache: make(map[string]*metadata.BackupMetadata),
	}
}

// Get retrieves backup metadata from cache or downloads it
func (c *BackupMetadataCache) Get(ctx context.Context, b *Backuper, backupName string) (*metadata.BackupMetadata, error) {
	// Try to get from cache first
	c.mutex.RLock()
	if cached, exists := c.cache[backupName]; exists {
		c.mutex.RUnlock()
		return cached, nil
	}
	c.mutex.RUnlock()

	// Download if not in cache
	c.mutex.Lock()
	defer c.mutex.Unlock()

	// Double-check in case another goroutine added it
	if cached, exists := c.cache[backupName]; exists {
		return cached, nil
	}

	// Download the metadata
	backupMetadata, err := b.ReadBackupMetadataRemote(ctx, backupName)
	if err != nil {
		return nil, err
	}

	// Cache it
	c.cache[backupName] = backupMetadata
	return backupMetadata, nil
}

// Clear removes all cached entries
func (c *BackupMetadataCache) Clear() {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.cache = make(map[string]*metadata.BackupMetadata)
}
