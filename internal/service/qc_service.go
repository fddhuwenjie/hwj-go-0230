package service

import (
	"context"
	"database/sql"

	"github.com/example/seqflow/internal/domain"
	"github.com/example/seqflow/internal/repository"
)

func (s *Service) GetQC(ctx context.Context, id int64) (*domain.QualityCheck, error) {
	return s.repos.QCs.GetByID(ctx, id)
}

func (s *Service) ListQCs(ctx context.Context, filter map[string]interface{}, limit, offset int) ([]*domain.QualityCheck, error) {
	return s.repos.QCs.List(ctx, filter, limit, offset)
}

func (s *Service) ReviewQC(ctx context.Context, id int64, comment, operator string) error {
	return s.withTransaction(ctx, func(_ *sql.Tx, repos *repository.Repositories) error {
		qc, err := repos.QCs.GetByID(ctx, id)
		if err != nil {
			return err
		}
		if err := qc.TransitionTo(domain.QCReviewed); err != nil {
			return err
		}
		qc.ReviewComment = comment
		qc.Version++
		qc.UpdatedAt = timeNow()
		if err := repos.QCs.Update(ctx, qc, qc.Version-1); err != nil {
			return err
		}
		return s.appendAudit(ctx, repos, "qc", id, "REVIEW", operator, comment)
	})
}
