package backup

import (
	"time"

	"github.com/rs/zerolog/log"
)

// PerformanceOptimizer applies performance optimizations for restore operations
type PerformanceOptimizer struct {
	originalConfig *ConfigSnapshot
}

// ConfigSnapshot stores original configuration values for restoration
type ConfigSnapshot struct {
	DownloadByPart      bool
	DownloadConcurrency uint8
	RetriesOnFailure    int
	RetriesDuration     time.Duration
	MaxConnections      int
}

// NewPerformanceOptimizer creates a new performance optimizer
func NewPerformanceOptimizer(b *Backuper) *PerformanceOptimizer {
	return &PerformanceOptimizer{
		originalConfig: &ConfigSnapshot{
			DownloadByPart:      b.cfg.General.DownloadByPart,
			DownloadConcurrency: b.cfg.General.DownloadConcurrency,
			RetriesOnFailure:    b.cfg.General.RetriesOnFailure,
			RetriesDuration:     b.cfg.General.RetriesDuration,
			MaxConnections:      b.cfg.ClickHouse.MaxConnections,
		},
	}
}

// ApplyOptimizations applies performance optimizations for incremental backup restore
func (po *PerformanceOptimizer) ApplyOptimizations(b *Backuper) {
	log.Info().Msg("Applying performance optimizations for incremental backup restore")

	// Enable download by part to prevent full chain downloads
	if !b.cfg.General.DownloadByPart {
		log.Info().Bool("old_value", b.cfg.General.DownloadByPart).Msg("Enabling download_by_part for optimized performance")
		b.cfg.General.DownloadByPart = true
	}

	// Optimize concurrency for metadata operations
	if b.cfg.General.DownloadConcurrency < 8 {
		oldConcurrency := b.cfg.General.DownloadConcurrency
		b.cfg.General.DownloadConcurrency = 16
		log.Info().
			Uint8("old_concurrency", oldConcurrency).
			Uint8("new_concurrency", b.cfg.General.DownloadConcurrency).
			Msg("Increased download concurrency for better metadata processing")
	}

	// Optimize retry settings for metadata operations
	if b.cfg.General.RetriesOnFailure > 5 {
		oldRetries := b.cfg.General.RetriesOnFailure
		b.cfg.General.RetriesOnFailure = 3
		log.Info().
			Int("old_retries", oldRetries).
			Int("new_retries", b.cfg.General.RetriesOnFailure).
			Msg("Optimized retry count for faster metadata operations")
	}

	if b.cfg.General.RetriesDuration > 10*time.Second {
		oldDuration := b.cfg.General.RetriesDuration
		b.cfg.General.RetriesDuration = 5 * time.Second
		log.Info().
			Dur("old_duration", oldDuration).
			Dur("new_duration", b.cfg.General.RetriesDuration).
			Msg("Optimized retry duration for faster metadata operations")
	}

	// Optimize ClickHouse connections
	if b.cfg.ClickHouse.MaxConnections < int(b.cfg.General.DownloadConcurrency) {
		oldConnections := b.cfg.ClickHouse.MaxConnections
		b.cfg.ClickHouse.MaxConnections = int(b.cfg.General.DownloadConcurrency)
		log.Info().
			Int("old_connections", oldConnections).
			Int("new_connections", b.cfg.ClickHouse.MaxConnections).
			Msg("Increased ClickHouse max connections to match concurrency")
	}
}

// RestoreOriginalConfiguration restores the original configuration
func (po *PerformanceOptimizer) RestoreOriginalConfiguration(b *Backuper) {
	log.Info().Msg("Restoring original configuration")

	b.cfg.General.DownloadByPart = po.originalConfig.DownloadByPart
	b.cfg.General.DownloadConcurrency = po.originalConfig.DownloadConcurrency
	b.cfg.General.RetriesOnFailure = po.originalConfig.RetriesOnFailure
	b.cfg.General.RetriesDuration = po.originalConfig.RetriesDuration
	b.cfg.ClickHouse.MaxConnections = po.originalConfig.MaxConnections
}
