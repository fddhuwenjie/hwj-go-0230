package service

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/example/seqflow/internal/domain"
	"github.com/example/seqflow/internal/repository"
)

func (s *Service) CreateLibrary(ctx context.Context, lib *domain.Library, idempotencyKey string) error {
	return s.withTransaction(ctx, func(tx *sql.Tx, txRepos *repository.Repositories) error {
		if idempotencyKey != "" {
			idempotencyKey = "library:create:" + idempotencyKey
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
		lib.Status = domain.LibraryDraft
		lib.Version = 1
		lib.CreatedAt = timeNow()
		lib.UpdatedAt = lib.CreatedAt
		if err := txRepos.Libraries.Create(ctx, lib); err != nil {
			return err
		}
		return s.appendAudit(ctx, txRepos, "library", lib.ID, "CREATE", "operator", fmt.Sprintf("library_code=%s", lib.LibraryCode))
	})
}

func (s *Service) AdapterLigation(ctx context.Context, libraryID int64, operator string) error {
	return s.withTransaction(ctx, func(tx *sql.Tx, txRepos *repository.Repositories) error {
		lib, err := txRepos.Libraries.GetByID(ctx, libraryID)
		if err != nil {
			return err
		}
		if lib.Status == domain.LibraryDraft {
			if err := lib.TransitionTo(domain.LibraryPending); err != nil {
				return err
			}
		}
		if err := lib.TransitionTo(domain.LibraryLigated); err != nil {
			return err
		}
		lib.Version++
		lib.UpdatedAt = timeNow()
		if err := txRepos.Libraries.Update(ctx, lib, lib.Version-1); err != nil {
			return err
		}
		return s.appendAudit(ctx, txRepos, "library", lib.ID, "ADAPTER_LIGATION", operator, "")
	})
}

func (s *Service) AmplificationRun(ctx context.Context, libraryID int64, run *domain.AmplificationRun, operator string) error {
	return s.withTransaction(ctx, func(tx *sql.Tx, txRepos *repository.Repositories) error {
		lib, err := txRepos.Libraries.GetByID(ctx, libraryID)
		if err != nil {
			return err
		}
		if lib.Status != domain.LibraryLigated {
			return domain.NewError("STATE_TRANSITION_INVALID", "文库必须处于 LIGATED 状态才能进行扩增", nil)
		}
		// 校验温度曲线
		if err := domain.ValidateTemperatureCurve(run.TemperatureCurve); err != nil {
			return err
		}
		run.LibraryID = libraryID
		run.Status = domain.RunDraft
		run.Version = 1
		run.CreatedAt = timeNow()
		run.UpdatedAt = run.CreatedAt
		if err := txRepos.Runs.Create(ctx, run); err != nil {
			return err
		}
		// 更新文库状态
		if err := lib.TransitionTo(domain.LibraryAmplified); err != nil {
			return err
		}
		lib.Version++
		lib.UpdatedAt = timeNow()
		if err := txRepos.Libraries.Update(ctx, lib, lib.Version-1); err != nil {
			return err
		}
		return s.appendAudit(ctx, txRepos, "library", lib.ID, "AMPLIFICATION_RUN", operator, fmt.Sprintf("run_code=%s", run.RunCode))
	})
}

func (s *Service) PurifyLibrary(ctx context.Context, libraryID int64, operator string) error {
	return s.withTransaction(ctx, func(tx *sql.Tx, txRepos *repository.Repositories) error {
		lib, err := txRepos.Libraries.GetByID(ctx, libraryID)
		if err != nil {
			return err
		}
		if err := lib.TransitionTo(domain.LibraryPurified); err != nil {
			return err
		}
		lib.Version++
		lib.UpdatedAt = timeNow()
		if err := txRepos.Libraries.Update(ctx, lib, lib.Version-1); err != nil {
			return err
		}
		return s.appendAudit(ctx, txRepos, "library", lib.ID, "PURIFY", operator, "")
	})
}

func (s *Service) QC(ctx context.Context, libraryID int64, qc *domain.QualityCheck, operator string) error {
	return s.withTransaction(ctx, func(tx *sql.Tx, txRepos *repository.Repositories) error {
		lib, err := txRepos.Libraries.GetByID(ctx, libraryID)
		if err != nil {
			return err
		}
		if lib.Status != domain.LibraryPurified {
			return domain.NewError("STATE_TRANSITION_INVALID", "文库必须处于 PURIFIED 状态才能进行质检", nil)
		}
		qc.LibraryID = libraryID
		qc.Status = domain.QCPending
		qc.Version = 1
		qc.CreatedAt = timeNow()
		qc.UpdatedAt = qc.CreatedAt
		if err := txRepos.QCs.Create(ctx, qc); err != nil {
			return err
		}
		if qc.Concentration >= domain.MinQCConcentration {
			qc.Status = domain.QCPassed
		} else {
			qc.Status = domain.QCFailed
		}
		qc.Version++
		if err := txRepos.QCs.Update(ctx, qc, qc.Version-1); err != nil {
			return err
		}
		// 更新文库状态
		if err := lib.TransitionTo(domain.LibraryQCCompleted); err != nil {
			return err
		}
		lib.Concentration = qc.Concentration
		lib.Version++
		lib.UpdatedAt = timeNow()
		if err := txRepos.Libraries.Update(ctx, lib, lib.Version-1); err != nil {
			return err
		}
		return s.appendAudit(ctx, txRepos, "library", lib.ID, "QC", operator, fmt.Sprintf("qc_code=%s, concentration=%.2f", qc.QCResultCode, qc.Concentration))
	})
}

func (s *Service) GetLibrary(ctx context.Context, id int64) (*domain.Library, error) {
	return s.repos.Libraries.GetByID(ctx, id)
}

func (s *Service) ListLibraries(ctx context.Context, filter map[string]interface{}, limit, offset int) ([]*domain.Library, error) {
	return s.repos.Libraries.List(ctx, filter, limit, offset)
}
