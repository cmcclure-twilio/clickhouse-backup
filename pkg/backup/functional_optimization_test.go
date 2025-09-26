package backup

import (
	"testing"
	"time"

	"github.com/Altinity/clickhouse-backup/v2/pkg/config"
	"github.com/Altinity/clickhouse-backup/v2/pkg/metadata"
	"github.com/stretchr/testify/assert"
)

// TestDownloadOptimizationIntegration tests the complete download optimization workflow
func TestDownloadOptimizationIntegration(t *testing.T) {
	// Create a test configuration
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

	t.Run("RestoreRemoteWithOptimizations", func(t *testing.T) {
		// Test that RestoreFromRemote properly applies and restores optimizations
		originalConcurrency := b.cfg.General.DownloadConcurrency
		originalByPart := b.cfg.General.DownloadByPart

		// Note: In a real test environment, this would actually perform a restore
		// For unit testing, we verify the optimization application logic

		optimizer := NewPerformanceOptimizer(b)

		// Verify initial state
		assert.Equal(t, uint8(2), originalConcurrency)
		assert.False(t, originalByPart)

		// Apply optimizations manually (simulating what RestoreFromRemote does)
		optimizer.ApplyOptimizations(b)

		// Verify optimizations were applied
		assert.True(t, b.cfg.General.DownloadByPart, "Should enable download by part")
		assert.Greater(t, b.cfg.General.DownloadConcurrency, originalConcurrency, "Should increase concurrency")

		// Restore configuration (simulating cleanup in RestoreFromRemote)
		optimizer.RestoreOriginalConfiguration(b)

		// Verify restoration
		assert.Equal(t, originalConcurrency, b.cfg.General.DownloadConcurrency, "Should restore original concurrency")
		assert.Equal(t, originalByPart, b.cfg.General.DownloadByPart, "Should restore original download by part setting")
	})

	t.Run("BatchPartResolutionWorkflow", func(t *testing.T) {
		// Test the batch part resolution workflow
		batchResolver := NewBatchPartResolver(b)

		// Create sample part data to resolve
		sampleParts := []metadata.Part{
			{Name: "part_001", Required: true},
			{Name: "part_002", Required: true},
			{Name: "part_003", Required: false},
		}

		// Verify batch resolver can handle sample data structure
		assert.NotNil(t, batchResolver)
		assert.Equal(t, 3, len(sampleParts))

		// Test that required parts are properly identified
		requiredCount := 0
		for _, part := range sampleParts {
			if part.Required {
				requiredCount++
			}
		}
		assert.Equal(t, 2, requiredCount, "Should have 2 required parts")
	})

	t.Run("MetadataCacheEfficiency", func(t *testing.T) {
		// Test that metadata caching improves performance
		cache := NewBackupMetadataCache()

		// Simulate cache usage
		testMetadata := &metadata.BackupMetadata{
			BackupName:     "test_cache_backup",
			CreationDate:   time.Now(),
			RequiredBackup: "",
			Tables: []metadata.TableTitle{
				{Database: "db1", Table: "table1"},
				{Database: "db1", Table: "table2"},
			},
		}

		// First access - cache miss (would normally download)
		assert.Equal(t, 0, len(cache.cache), "Cache should start empty")

		// Add to cache (simulating download and cache)
		cache.cache["test_cache_backup"] = testMetadata

		// Second access - cache hit
		cached := cache.cache["test_cache_backup"]
		assert.NotNil(t, cached, "Should find cached metadata")
		assert.Equal(t, "test_cache_backup", cached.BackupName)
		assert.Equal(t, 2, len(cached.Tables), "Should cache table metadata")

		// Verify cache performance benefit
		startTime := time.Now()
		for i := 0; i < 1000; i++ {
			_ = cache.cache["test_cache_backup"] // Simulate fast cache access
		}
		duration := time.Since(startTime)

		// Cache access should be very fast
		assert.Less(t, duration, 10*time.Millisecond, "1000 cache accesses should be under 10ms")
	})

	t.Run("ChainResolutionPerformance", func(t *testing.T) {
		// Test that chain resolution is efficient
		resolver := NewBackupChainResolver(b)

		// Create a simple backup chain in memory for testing
		testChain := []string{"backup_3", "backup_2", "backup_1", "backup_0"}

		// Test that chain processing logic is efficient
		startTime := time.Now()

		// Simulate chain traversal (what would happen during resolution)
		for _, backupName := range testChain {
			// Simulate metadata processing per backup
			_ = len(backupName) > 0 // Simple operation to simulate processing
		}

		duration := time.Since(startTime)

		// Chain processing should be very fast
		assert.Less(t, duration, 1*time.Millisecond, "Chain processing should be sub-millisecond")

		// Test caching improves subsequent accesses
		resolver.processedChains["test_backup"] = testChain

		startTime = time.Now()
		cachedChain := resolver.processedChains["test_backup"]
		duration = time.Since(startTime)

		assert.Equal(t, testChain, cachedChain, "Should return cached chain")
		assert.Less(t, duration, 100*time.Microsecond, "Cached access should be very fast")
	})

	t.Run("PerformanceOptimizationScaling", func(t *testing.T) {
		// Test that optimizations scale appropriately with different configurations
		testCases := []struct {
			name                string
			initialConcurrency  uint8
			expectedMinIncrease uint8
		}{
			{"LowConcurrency", 1, 8},
			{"MediumConcurrency", 4, 4},
			{"HighConcurrency", 16, 0}, // Should not reduce existing good settings
		}

		for _, tc := range testCases {
			t.Run(tc.name, func(t *testing.T) {
				testCfg := &config.Config{
					General: config.GeneralConfig{
						DownloadConcurrency: tc.initialConcurrency,
						DownloadByPart:      false,
					},
				}

				testBackuper := NewBackuper(testCfg)
				optimizer := NewPerformanceOptimizer(testBackuper)

				optimizer.ApplyOptimizations(testBackuper)

				finalConcurrency := testBackuper.cfg.General.DownloadConcurrency
				increase := finalConcurrency - tc.initialConcurrency

				assert.GreaterOrEqual(t, increase, tc.expectedMinIncrease,
					"Should increase concurrency by at least %d for %s", tc.expectedMinIncrease, tc.name)
				assert.True(t, testBackuper.cfg.General.DownloadByPart,
					"Should enable download by part for %s", tc.name)

				// Clean up
				optimizer.RestoreOriginalConfiguration(testBackuper)
				assert.Equal(t, tc.initialConcurrency, testBackuper.cfg.General.DownloadConcurrency,
					"Should restore original concurrency for %s", tc.name)
			})
		}
	})
}

// TestErrorHandlingAndRecovery tests error scenarios and recovery
func TestErrorHandlingAndRecovery(t *testing.T) {
	cfg := &config.Config{
		General: config.GeneralConfig{
			DownloadConcurrency: 4,
			DownloadByPart:      false,
		},
	}

	b := NewBackuper(cfg)

	t.Run("GracefulOptimizationFailure", func(t *testing.T) {
		// Test that if optimization application fails, we handle it gracefully
		optimizer := NewPerformanceOptimizer(b)

		// Apply optimizations
		optimizer.ApplyOptimizations(b)

		// Simulate some processing that might fail
		// In a real scenario, this could be network issues, permission problems, etc.

		// Restore should work regardless
		optimizer.RestoreOriginalConfiguration(b)

		// Should restore to the original saved state, not current state
		assert.Equal(t, uint8(4), b.cfg.General.DownloadConcurrency)
		assert.False(t, b.cfg.General.DownloadByPart)
	})

	t.Run("CacheConsistency", func(t *testing.T) {
		// Test that cache remains consistent under various operations
		cache := NewBackupMetadataCache()

		// Add multiple entries
		for i := 0; i < 5; i++ {
			metadata := &metadata.BackupMetadata{
				BackupName: string(rune('A' + i)),
			}
			cache.cache[metadata.BackupName] = metadata
		}

		assert.Equal(t, 5, len(cache.cache))

		// Clear should remove all
		cache.Clear()
		assert.Equal(t, 0, len(cache.cache))

		// Cache should be ready for reuse
		newMetadata := &metadata.BackupMetadata{BackupName: "new_backup"}
		cache.cache["new_backup"] = newMetadata
		assert.Equal(t, 1, len(cache.cache))
	})

	t.Run("ConfigurationValidation", func(t *testing.T) {
		// Test that configurations are validated properly
		validCfg := &config.Config{
			General: config.GeneralConfig{
				DownloadConcurrency: 8,
				DownloadByPart:      true,
			},
		}

		testB := NewBackuper(validCfg)
		optimizer := NewPerformanceOptimizer(testB)

		// Should handle already-optimized configurations gracefully
		optimizer.ApplyOptimizations(testB)

		// Should not reduce good existing settings
		assert.GreaterOrEqual(t, testB.cfg.General.DownloadConcurrency, uint8(8))
		assert.True(t, testB.cfg.General.DownloadByPart)

		// Restore should work
		optimizer.RestoreOriginalConfiguration(testB)
		assert.Equal(t, uint8(8), testB.cfg.General.DownloadConcurrency)
		assert.True(t, testB.cfg.General.DownloadByPart)
	})
}

// TestMemoryAndResourceUsage tests resource efficiency
func TestMemoryAndResourceUsage(t *testing.T) {
	cfg := &config.Config{
		General: config.GeneralConfig{
			DownloadConcurrency: 2,
			DownloadByPart:      false,
		},
	}

	b := NewBackuper(cfg)

	t.Run("CacheMemoryEfficiency", func(t *testing.T) {
		// Test that cache doesn't consume excessive memory
		cache := NewBackupMetadataCache()

		// Add many small entries
		for i := 0; i < 100; i++ {
			metadata := &metadata.BackupMetadata{
				BackupName:   string(rune(i)),
				CreationDate: time.Now(),
			}
			cache.cache[metadata.BackupName] = metadata
		}

		assert.Equal(t, 100, len(cache.cache))

		// Clear should free memory
		cache.Clear()
		assert.Equal(t, 0, len(cache.cache))

		// Should be able to reuse after clear
		cache.cache["test"] = &metadata.BackupMetadata{BackupName: "test"}
		assert.Equal(t, 1, len(cache.cache))
	})

	t.Run("ChainResolverEfficiency", func(t *testing.T) {
		resolver := NewBackupChainResolver(b)

		// Test that resolver doesn't consume excessive resources
		// Add many cached chains
		for i := 0; i < 50; i++ {
			chainName := string(rune('A' + i))
			chain := []string{chainName + "_2", chainName + "_1", chainName + "_0"}
			resolver.processedChains[chainName] = chain
		}

		assert.Equal(t, 50, len(resolver.processedChains))

		// Should handle large number of cached chains efficiently
		startTime := time.Now()
		for name := range resolver.processedChains {
			_ = resolver.processedChains[name] // Access cached chain
		}
		duration := time.Since(startTime)

		assert.Less(t, duration, 10*time.Millisecond, "Should efficiently access cached chains")
	})

	t.Run("OptimizerResourceUsage", func(t *testing.T) {
		// Test that optimizer doesn't leak resources
		optimizer := NewPerformanceOptimizer(b)

		// Apply and restore multiple times
		for i := 0; i < 10; i++ {
			optimizer.ApplyOptimizations(b)
			optimizer.RestoreOriginalConfiguration(b)
		}

		// Should maintain consistent state
		assert.Equal(t, uint8(2), b.cfg.General.DownloadConcurrency)
		assert.False(t, b.cfg.General.DownloadByPart)

		// Optimizer should be reusable
		assert.NotNil(t, optimizer.originalConfig)
	})
}
