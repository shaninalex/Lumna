package infra

import (
	"context"
	"log/slog"
	"runtime/debug"
	"time"

	"gitlab.com/shaninalex/lumna/app/core/errs"
	"gitlab.com/shaninalex/lumna/app/modules/auth/internal/domain"
	"gitlab.com/shaninalex/lumna/app/platform/clock"
)

const (
	defaultCleanerInterval  = 15 * time.Minute
	defaultCleanerRetention = 24 * time.Hour
	defaultCleanerBatchSize = 500
)

type SessionsCleaner struct {
	repo      domain.SessionRepo
	log       *slog.Logger
	clk       clock.Clock
	interval  time.Duration
	retention time.Duration
	batchSize int
}

func NewSessionsCleaner(repo domain.SessionRepo, log *slog.Logger, clk clock.Clock) *SessionsCleaner {
	return &SessionsCleaner{
		repo:      repo,
		log:       log,
		clk:       clk,
		interval:  defaultCleanerInterval,
		retention: defaultCleanerRetention,
		batchSize: defaultCleanerBatchSize,
	}
}

func (s *SessionsCleaner) Run(ctx context.Context) {
	ticker := time.NewTicker(s.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			s.Tick(ctx)
		case <-ctx.Done():
			return
		}
	}
}

func (s *SessionsCleaner) Tick(ctx context.Context) {
	defer func() {
		if r := recover(); r != nil && s.log != nil {
			s.log.Error("sessions cleaner panic", "panic", r, "stack", string(debug.Stack()))
		}
	}()

	cutoff := s.clk.Now().Add(-s.retention)
	var total int64
	for {
		deleted, err := s.repo.DeleteExpiredOrRevokedBefore(ctx, cutoff, s.batchSize)
		if err != nil {
			if s.log != nil {
				s.log.ErrorContext(ctx, "sessions cleaner delete failed", errs.Attr(err))
			}
			return
		}
		total += deleted
		if deleted < int64(s.batchSize) {
			break
		}
	}
	if total > 0 && s.log != nil {
		s.log.Info("sessions cleaner removed expired sessions", "count", total)
	}
}
