package backup

import (
	"testing"
	"time"

	"github.com/Altinity/clickhouse-backup/v2/pkg/config"
	"github.com/Altinity/clickhouse-backup/v2/pkg/metadata"
	"github.com/stretchr/testify/assert"
)

// TestOptimizationComponentsCreation tests that our new components can be created
func TestOptimizationComponentsCreation(t *testing.T) {
	// Create a backuper instance with test configuration
	cfg := &config.Config{
		General: config.GeneralConfig{
			RemoteStorage:       "s3",
			DownloadByPart:      false,
			DownloadConcurrency: 2,
			MaxFileSize:         10 * 1024 * 1024, // 10MB
		},
		S3: config.S3Config{
			AccessKey: "test",
			SecretKey: "test",
			Bucket:    "test-bucket",
			Path:      "test-path",
		},
	}

	b := NewBackuper(cfg)

	// Test metadata cache functionality
	t.Run("MetadataCache", func(t *testing.T) {
		cache := NewBackupMetadataCache()

		// Test cache operations
		testMetadata := &metadata.BackupMetadata{
			BackupName:     "test_backup_001",
			CreationDate:   time.Now(),
			RequiredBackup: "",
		}

		// Cache should start empty
		assert.Equal(t, 0, len(cache.cache))

		// Add to cache directly (for testing)
		cache.cache["test_backup_001"] = testMetadata

		// Should now exist
		assert.Equal(t, 1, len(cache.cache))
		assert.Equal(t, "test_backup_001", cache.cache["test_backup_001"].BackupName)

		// Clear cache
		cache.Clear()
		assert.Equal(t, 0, len(cache.cache))
	})

	// Test backup chain resolver creation
	t.Run("BackupChainResolver", func(t *testing.T) {
		resolver := NewBackupChainResolver(b)

		// Test that resolver was created properly
		assert.NotNil(t, resolver)
		assert.NotNil(t, resolver.cache)
		assert.NotNil(t, resolver.backuper)
		assert.NotNil(t, resolver.processedChains)

		// Test initial state
		assert.Equal(t, 0, len(resolver.processedChains))
	})

	// Test batch part resolver creation
	t.Run("BatchPartResolver", func(t *testing.T) {
		batchResolver := NewBatchPartResolver(b)

		// Test that batch resolver was created properly
		assert.NotNil(t, batchResolver)
		assert.NotNil(t, batchResolver.chainResolver)
	})

	// Test performance optimizer
	t.Run("PerformanceOptimizer", func(t *testing.T) {
		optimizer := NewPerformanceOptimizer(b)

		// Test that optimizer was created properly
		assert.NotNil(t, optimizer)

		// Test applying optimizations
		originalConcurrency := b.cfg.General.DownloadConcurrency
		optimizer.ApplyOptimizations(b)

		// Verify optimizations were applied
		assert.True(t, b.cfg.General.DownloadByPart, "DownloadByPart should be enabled")
		assert.Greater(t, b.cfg.General.DownloadConcurrency, originalConcurrency, "Concurrency should be increased")

		// Test restoring original configuration
		optimizer.RestoreOriginalConfiguration(b)

		// Verify restoration
		assert.Equal(t, originalConcurrency, b.cfg.General.DownloadConcurrency, "Concurrency should be restored")
	})
}

// TestConfigurationHandling tests configuration changes
func TestConfigurationHandling(t *testing.T) {
	t.Run("ConfigurationSnapshot", func(t *testing.T) {
		cfg := &config.Config{
			General: config.GeneralConfig{
				DownloadByPart:      false,
				DownloadConcurrency: 4,
				MaxFileSize:         1024 * 1024,
			},
		}

		b := NewBackuper(cfg)
		optimizer := NewPerformanceOptimizer(b)

		// Test applying optimizations
		originalConcurrency := b.cfg.General.DownloadConcurrency
		optimizer.ApplyOptimizations(b)

		// Verify optimizations were applied
		assert.True(t, b.cfg.General.DownloadByPart)
		assert.Greater(t, b.cfg.General.DownloadConcurrency, originalConcurrency)

		// Restore original configuration
		optimizer.RestoreOriginalConfiguration(b)

		// Verify restoration worked
		assert.Equal(t, originalConcurrency, b.cfg.General.DownloadConcurrency)
		assert.False(t, b.cfg.General.DownloadByPart)
	})

	t.Run("ExistingGoodConfiguration", func(t *testing.T) {
		// Test that existing good configurations aren't degraded
		cfg := &config.Config{
			General: config.GeneralConfig{
				DownloadByPart:      true,             // User already has this enabled
				DownloadConcurrency: 16,               // User already has high concurrency
				MaxFileSize:         50 * 1024 * 1024, // 50MB
			},
		}

		b := NewBackuper(cfg)
		optimizer := NewPerformanceOptimizer(b)

		// Apply optimizations
		optimizer.ApplyOptimizations(b)

		// Should not reduce user's existing good settings
		assert.True(t, b.cfg.General.DownloadByPart)
		assert.GreaterOrEqual(t, b.cfg.General.DownloadConcurrency, uint8(16))

		// Restore should work
		optimizer.RestoreOriginalConfiguration(b)

		assert.True(t, b.cfg.General.DownloadByPart)
		assert.Equal(t, uint8(16), b.cfg.General.DownloadConcurrency)
	})
}
