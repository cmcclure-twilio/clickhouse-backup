package backup

import (
	"context"
	"fmt"

	"github.com/Altinity/clickhouse-backup/v2/pkg/metadata"
)

// BackupChainResolver efficiently resolves backup chains and finds required parts
type BackupChainResolver struct {
	cache           *BackupMetadataCache
	backuper        *Backuper
	processedChains map[string][]string // backupName -> chain of backup names
}

// NewBackupChainResolver creates a new chain resolver
func NewBackupChainResolver(b *Backuper) *BackupChainResolver {
	return &BackupChainResolver{
		cache:           NewBackupMetadataCache(),
		backuper:        b,
		processedChains: make(map[string][]string),
	}
}

// ResolveBackupChain resolves the complete backup chain for a given backup
func (r *BackupChainResolver) ResolveBackupChain(ctx context.Context, backupName string) ([]string, error) {
	if chain, exists := r.processedChains[backupName]; exists {
		return chain, nil
	}

	var chain []string
	currentBackup := backupName

	for currentBackup != "" {
		chain = append(chain, currentBackup)

		backupMetadata, err := r.cache.Get(ctx, r.backuper, currentBackup)
		if err != nil {
			return nil, fmt.Errorf("failed to get metadata for backup %s: %v", currentBackup, err)
		}

		currentBackup = backupMetadata.RequiredBackup
	}

	r.processedChains[backupName] = chain
	return chain, nil
}

// FindPartInChain efficiently finds a part in the backup chain
func (r *BackupChainResolver) FindPartInChain(ctx context.Context, backupName string, tableTitle metadata.TableTitle, partName string) (*PartLocation, error) {
	chain, err := r.ResolveBackupChain(ctx, backupName)
	if err != nil {
		return nil, err
	}

	// Search through the chain from most recent to oldest
	for _, chainBackupName := range chain {
		_, err := r.cache.Get(ctx, r.backuper, chainBackupName)
		if err != nil {
			continue
		}

		// Check if this backup has the table
		tableMeta, err := r.backuper.downloadTableMetadataIfNotExists(ctx, chainBackupName, tableTitle)
		if err != nil {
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

	return nil, fmt.Errorf("part %s not found in backup chain for %s", partName, backupName)
}

// PartLocation represents where a part is located in the backup chain
type PartLocation struct {
	BackupName string
	DiskName   string
	Part       metadata.Part
	TableMeta  *metadata.TableMetadata
}
