package service

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/example/seqflow/internal/domain"
	"github.com/example/seqflow/internal/repository"
)

func (s *Service) CreateSample(ctx context.Context, sample *domain.Sample, idempotencyKey string) error {
	return s.withTransaction(ctx, func(tx *sql.Tx, txRepos *repository.Repositories) error {
		if idempotencyKey != "" {
			idempotencyKey = "sample:create:" + idempotencyKey
			exists, err := txRepos.Idempotency.Check(ctx, idempotencyKey)
			if err != nil {
				return err
			}
			if exists {
				return domain.NewError("IDEMPOTENCY_CONFLICT", "重复请求", nil)
			}
			if err := txRepos.Idempotency.Store(ctx, idempotencyKey); err != nil {
				return err
			}
		}
		if err := domain.ValidateSampleDegradationRecorded(sample.Degradation); err != nil {
			return err
		}
		sample.Status = domain.SampleDraft
		sample.Version = 1
		sample.CreatedAt = timeNow()
		sample.UpdatedAt = sample.CreatedAt
		if err := txRepos.Samples.Create(ctx, sample); err != nil {
			return err
		}
		return s.appendAudit(ctx, txRepos, "sample", sample.ID, "CREATE", "operator", fmt.Sprintf("sample_code=%s", sample.SampleCode))
	})
}

func (s *Service) DiluteSample(ctx context.Context, sampleID int64, operator string) error {
	return s.withTransaction(ctx, func(tx *sql.Tx, txRepos *repository.Repositories) error {
		sample, err := txRepos.Samples.GetByID(ctx, sampleID)
		if err != nil {
			return err
		}
		if err := sample.TransitionTo(domain.SamplePending); err != nil {
			return err
		}
		sample.Version++
		sample.UpdatedAt = timeNow()
		if err := txRepos.Samples.Update(ctx, sample, sample.Version-1); err != nil {
			return err
		}
		return s.appendAudit(ctx, txRepos, "sample", sample.ID, "DILUTE", operator, "")
	})
}

func (s *Service) CancelSample(ctx context.Context, sampleID int64, operator string) error {
	return s.withTransaction(ctx, func(tx *sql.Tx, txRepos *repository.Repositories) error {
		sample, err := txRepos.Samples.GetByID(ctx, sampleID)
		if err != nil {
			return err
		}
		if err := sample.TransitionTo(domain.SampleCancelled); err != nil {
			return err
		}
		sample.Version++
		sample.UpdatedAt = timeNow()
		if err := txRepos.Samples.Update(ctx, sample, sample.Version-1); err != nil {
			return err
		}
		return s.appendAudit(ctx, txRepos, "sample", sample.ID, "CANCEL", operator, "")
	})
}

func (s *Service) GetSample(ctx context.Context, id int64) (*domain.Sample, error) {
	return s.repos.Samples.GetByID(ctx, id)
}

func (s *Service) ListSamples(ctx context.Context, filter map[string]interface{}, limit, offset int) ([]*domain.Sample, error) {
	return s.repos.Samples.List(ctx, filter, limit, offset)
}
