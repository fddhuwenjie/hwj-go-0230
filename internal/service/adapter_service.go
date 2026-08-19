package service

import (
	"context"
	"database/sql"

	"github.com/example/seqflow/internal/domain"
	"github.com/example/seqflow/internal/repository"
)

func (s *Service) CreateAdapter(ctx context.Context, adapter *domain.AdapterBatch, idempotencyKey string) error {
	return s.withTransaction(ctx, func(_ *sql.Tx, repos *repository.Repositories) error {
		if idempotencyKey != "" {
			idempotencyKey = "adapter:create:" + idempotencyKey
			exists, err := repos.Idempotency.Check(ctx, idempotencyKey)
			if err != nil {
				return err
			}
			if exists {
				return domain.NewError("IDEMPOTENCY_CONFLICT", "重复请求", nil)
			}
			if err := repos.Idempotency.Store(ctx, idempotencyKey); err != nil {
				return err
			}
		}
		adapter.Status = domain.AdapterAvailable
		adapter.Version = 1
		adapter.UsedCount = 0
		adapter.CreatedAt = timeNow()
		adapter.UpdatedAt = adapter.CreatedAt
		if err := repos.Adapters.Create(ctx, adapter); err != nil {
			return err
		}
		return s.appendAudit(ctx, repos, "adapter", adapter.ID, "CREATE", "operator", adapter.BatchCode)
	})
}

func (s *Service) GetAdapter(ctx context.Context, id int64) (*domain.AdapterBatch, error) {
	return s.repos.Adapters.GetByID(ctx, id)
}

func (s *Service) ListAdapters(ctx context.Context, filter map[string]interface{}, limit, offset int) ([]*domain.AdapterBatch, error) {
	return s.repos.Adapters.List(ctx, filter, limit, offset)
}

func (s *Service) CancelAdapter(ctx context.Context, id int64, operator string) error {
	return s.withTransaction(ctx, func(_ *sql.Tx, repos *repository.Repositories) error {
		adapter, err := repos.Adapters.GetByID(ctx, id)
		if err != nil {
			return err
		}
		if adapter.Status == domain.AdapterDepleted {
			return domain.NewError("STATE_TRANSITION_INVALID", "已耗尽的接头批次不能取消", nil)
		}
		adapter.Status = domain.AdapterCancelled
		adapter.Version++
		adapter.UpdatedAt = timeNow()
		if err := repos.Adapters.Update(ctx, adapter, adapter.Version-1); err != nil {
			return err
		}
		return s.appendAudit(ctx, repos, "adapter", id, "CANCEL", operator, "")
	})
}
