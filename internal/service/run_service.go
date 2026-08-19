package service

import (
	"context"
	"database/sql"

	"github.com/example/seqflow/internal/domain"
	"github.com/example/seqflow/internal/repository"
)

func (s *Service) GetRun(ctx context.Context, id int64) (*domain.AmplificationRun, error) {
	return s.repos.Runs.GetByID(ctx, id)
}

func (s *Service) ListRuns(ctx context.Context, filter map[string]interface{}, limit, offset int) ([]*domain.AmplificationRun, error) {
	return s.repos.Runs.List(ctx, filter, limit, offset)
}

func (s *Service) ValidateRun(ctx context.Context, id int64, operator string) error {
	return s.withTransaction(ctx, func(_ *sql.Tx, repos *repository.Repositories) error {
		run, err := repos.Runs.GetByID(ctx, id)
		if err != nil {
			return err
		}
		if err := domain.ValidateTemperatureCurve(run.TemperatureCurve); err != nil {
			return err
		}
		if run.Status == domain.RunDraft {
			if err := run.TransitionTo(domain.RunScheduled); err != nil {
				return err
			}
			if err := run.TransitionTo(domain.RunInProgress); err != nil {
				return err
			}
		}
		if err := run.TransitionTo(domain.RunValidated); err != nil {
			return err
		}
		run.ValidatedCurve = true
		run.Version++
		run.UpdatedAt = timeNow()
		if err := repos.Runs.Update(ctx, run, run.Version-1); err != nil {
			return err
		}
		return s.appendAudit(ctx, repos, "run", id, "VALIDATE", operator, "")
	})
}

func (s *Service) CancelRun(ctx context.Context, id int64, operator string) error {
	return s.withTransaction(ctx, func(_ *sql.Tx, repos *repository.Repositories) error {
		run, err := repos.Runs.GetByID(ctx, id)
		if err != nil {
			return err
		}
		if err := run.TransitionTo(domain.RunCancelled); err != nil {
			return err
		}
		run.Version++
		run.UpdatedAt = timeNow()
		if err := repos.Runs.Update(ctx, run, run.Version-1); err != nil {
			return err
		}
		return s.appendAudit(ctx, repos, "run", id, "CANCEL", operator, "")
	})
}
