package backup

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/Altinity/clickhouse-backup/v2/pkg/metadata"
	"github.com/rs/zerolog/log"
)

// BatchPartResolver processes multiple parts efficiently using batch operations
type BatchPartResolver struct {
	chainResolver *BackupChainResolver
	processed     map[string]bool // part names that have been processed
	mutex         sync.Mutex
}

// NewBatchPartResolver creates a new batch part resolver
func NewBatchPartResolver(b *Backuper) *BatchPartResolver {
	return &BatchPartResolver{
		chainResolver: NewBackupChainResolver(b),
		processed:     make(map[string]bool),
	}
}

// BatchResolvePartsLocation resolves locations for multiple parts in parallel
func (r *BatchPartResolver) BatchResolvePartsLocation(ctx context.Context, backupName string, tableTitle metadata.TableTitle, partNames []string) (map[string]*PartLocation, error) {
	start := time.Now()
	defer func() {
		log.Debug().
			Str("operation", "BatchResolvePartsLocation").
			Str("duration", time.Since(start).String()).
			Int("part_count", len(partNames)).
			Msg("completed")
	}()

	results := make(map[string]*PartLocation)
	var resultsMutex sync.Mutex
	var wg sync.WaitGroup
	semaphore := make(chan struct{}, 10) // Limit concurrent operations

	// Pre-resolve the backup chain once
	chain, err := r.chainResolver.ResolveBackupChain(ctx, backupName)
	if err != nil {
		return nil, fmt.Errorf("failed to resolve backup chain: %v", err)
	}

	log.Debug().
		Str("backup", backupName).
		Strs("chain", chain).
		Int("part_count", len(partNames)).
		Msg("starting batch part resolution")

	for _, partName := range partNames {
		wg.Add(1)
		go func(pName string) {
			defer wg.Done()
			semaphore <- struct{}{}        // Acquire
			defer func() { <-semaphore }() // Release

			location, err := r.findPartInResolvedChain(ctx, chain, tableTitle, pName)

			resultsMutex.Lock()
			if err != nil {
				log.Warn().
					Str("part", pName).
					Err(err).
					Msg("failed to find part in chain")
				results[pName] = nil
			} else {
				results[pName] = location
			}
			resultsMutex.Unlock()
		}(partName)
	}

	wg.Wait()
	return results, nil
}

// findPartInResolvedChain searches for a part in an already-resolved backup chain
func (r *BatchPartResolver) findPartInResolvedChain(ctx context.Context, chain []string, tableTitle metadata.TableTitle, partName string) (*PartLocation, error) {
	// Search through the chain from most recent to oldest
	for _, chainBackupName := range chain {
		_, err := r.chainResolver.cache.Get(ctx, r.chainResolver.backuper, chainBackupName)
		if err != nil {
			log.Warn().
				Str("backup", chainBackupName).
				Err(err).
				Msg("failed to get backup metadata from cache")
			continue
		}

		// Try to get table metadata
		tableMeta, err := r.chainResolver.backuper.downloadTableMetadataIfNotExists(ctx, chainBackupName, tableTitle)
		if err != nil {
			log.Debug().
				Str("backup", chainBackupName).
				Str("table", fmt.Sprintf("%s.%s", tableTitle.Database, tableTitle.Table)).
				Err(err).
				Msg("table metadata not found in this backup")
			continue
		}

		// Look for the part in all disks
		for diskName, parts := range tableMeta.Parts {
			for _, part := range parts {
				if part.Name == partName {
					return &PartLocation{
						BackupName: chainBackupName,
						DiskName:   diskName,
						Part:       part,
						TableMeta:  tableMeta,
					}, nil
				}
			}
		}
	}

	return nil, fmt.Errorf("part %s not found in backup chain", partName)
}
