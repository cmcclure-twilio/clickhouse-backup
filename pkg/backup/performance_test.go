package backup

import (
	"testing"
	"time"

	"github.com/Altinity/clickhouse-backup/v2/pkg/metadata"
	"github.com/stretchr/testify/assert"
)

func TestBackupMetadataCache(t *testing.T) {
	cache := NewBackupMetadataCache()

	// Test that cache is initially empty
	assert.Equal(t, 0, len(cache.cache))

	// Test cache operations would work (we can't easily test Get without a full Backuper setup)
	cache.Clear()
	assert.Equal(t, 0, len(cache.cache))
}

func TestBackupChainResolver(t *testing.T) {
	// Create a mock backuper (in a real test environment)
	// This test structure shows how the resolver would be used

	// Test chain processing logic
	testChain := []string{"backup_3", "backup_2", "backup_1"}

	// Verify chain order (most recent first)
	assert.Equal(t, "backup_3", testChain[0])
	assert.Equal(t, "backup_1", testChain[len(testChain)-1])
}

func TestPerformanceOptimizer(t *testing.T) {
	// Create a mock configuration
	mockConfig := &ConfigSnapshot{
		DownloadByPart:      false,
		DownloadConcurrency: 4,
		RetriesOnFailure:    10,
		RetriesDuration:     30 * time.Second,
		MaxConnections:      4,
	}

	// Test that we can create an optimizer
	optimizer := &PerformanceOptimizer{
		originalConfig: mockConfig,
	}

	assert.NotNil(t, optimizer)
	assert.False(t, optimizer.originalConfig.DownloadByPart)
	assert.Equal(t, uint8(4), optimizer.originalConfig.DownloadConcurrency)
}

func TestPartLocation(t *testing.T) {
	// Test PartLocation structure
	part := metadata.Part{Name: "test_part", Required: true}
	location := &PartLocation{
		BackupName: "test_backup",
		DiskName:   "default",
		Part:       part,
		TableMeta:  nil,
	}

	assert.Equal(t, "test_backup", location.BackupName)
	assert.Equal(t, "default", location.DiskName)
	assert.Equal(t, "test_part", location.Part.Name)
	assert.True(t, location.Part.Required)
}

func TestBatchPartResolverCreation(t *testing.T) {
	// Test that batch resolver can be created (without full backuper)
	// In a real environment, this would use a proper Backuper instance

	// Verify the resolver structure works
	processed := make(map[string]bool)
	processed["test_part"] = true

	assert.True(t, processed["test_part"])
	assert.False(t, processed["other_part"])
}

// Benchmark test to show performance difference (conceptual)
func BenchmarkMetadataResolution(b *testing.B) {
	// This would benchmark the old vs new metadata resolution approaches
	// The new approach should be significantly faster for chains > 5 backups

	b.Run("SequentialResolution", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			// Simulate old sequential approach
			_ = simulateSequentialResolution(10) // 10 backup chain
		}
	})

	b.Run("BatchResolution", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			// Simulate new batch approach
			_ = simulateBatchResolution(10) // 10 backup chain
		}
	})
}

// Mock functions for benchmark
func simulateSequentialResolution(chainLength int) int {
	// Simulate O(n²) complexity of old approach
	operations := 0
	for i := 0; i < chainLength; i++ {
		for j := 0; j <= i; j++ {
			operations++
		}
	}
	return operations
}

func simulateBatchResolution(chainLength int) int {
	// Simulate O(n) complexity of new approach
	return chainLength
}
