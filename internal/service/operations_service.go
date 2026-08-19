package service

import (
	"context"
	"database/sql"

	"github.com/example/seqflow/internal/domain"
	"github.com/example/seqflow/internal/repository"
)

func (s *Service) CancelLibrary(ctx context.Context, id int64, operator string) error {
	return s.withTransaction(ctx, func(_ *sql.Tx, repos *repository.Repositories) error {
		lib, err := repos.Libraries.GetByID(ctx, id)
		if err != nil {
			return err
		}
		if err := lib.TransitionTo(domain.LibraryCancelled); err != nil {
			return err
		}
		lib.Version++
		lib.UpdatedAt = timeNow()
		if err := repos.Libraries.Update(ctx, lib, lib.Version-1); err != nil {
			return err
		}
		return s.appendAudit(ctx, repos, "library", id, "CANCEL", operator, "")
	})
}

func (s *Service) CancelPool(ctx context.Context, id int64, operator string) error {
	return s.withTransaction(ctx, func(_ *sql.Tx, repos *repository.Repositories) error {
		pool, err := repos.Pools.GetByID(ctx, id)
		if err != nil {
			return err
		}
		if pool.Status == "SEQUENCING" {
			return domain.NewError("POOL_STATUS_INVALID", "已登记上机的混合池不能取消", nil)
		}
		pool.Status = "CANCELLED"
		pool.Version++
		pool.UpdatedAt = timeNow()
		if err := repos.Pools.Update(ctx, pool, pool.Version-1); err != nil {
			return err
		}
		return s.appendAudit(ctx, repos, "pool", id, "CANCEL", operator, "")
	})
}

func (s *Service) ListAudit(ctx context.Context, filter map[string]interface{}, limit, offset int) ([]*domain.AuditRecord, error) {
	return s.repos.Audits.List(ctx, filter, limit, offset)
}

func (s *Service) ListBackgroundTasks(ctx context.Context, filter map[string]interface{}, limit, offset int) ([]*domain.BackgroundTask, error) {
	return s.repos.Background.List(ctx, filter, limit, offset)
}

func (s *Service) RetryBackgroundTask(ctx context.Context, id int64, operator string) error {
	task, err := s.repos.Background.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if task.Status == "COMPLETED" {
		return domain.NewError("STATE_TRANSITION_INVALID", "已完成任务不能重试", nil)
	}
	task.Status = "PENDING"
	task.NextRunAt = timeNow()
	task.LastError = ""
	task.UpdatedAt = timeNow()
	if err := s.repos.Background.Update(ctx, task); err != nil {
		return err
	}
	return nil
}
