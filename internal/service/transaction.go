package service

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/example/seqflow/internal/domain"
	"github.com/example/seqflow/internal/repository"
	"github.com/example/seqflow/internal/repository/sqlite"
)

type Service struct {
	repos  *repository.Repositories
	db     *sql.DB
	logger interface{}
}

func NewService(repos *repository.Repositories, db *sql.DB, logger interface{}) *Service {
	return &Service{
		repos:  repos,
		db:     db,
		logger: logger,
	}
}

func (s *Service) withTransaction(ctx context.Context, fn func(tx *sql.Tx, repos *repository.Repositories) error) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	// 创建基于事务的仓库
	txRepos := sqlite.NewRepositoriesFromTx(tx)
	err = fn(tx, txRepos)
	if err != nil {
		if rbErr := tx.Rollback(); rbErr != nil {
			return fmt.Errorf("rollback failed: %v, original: %w", rbErr, err)
		}
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	return nil
}

func (s *Service) appendAudit(ctx context.Context, txRepos *repository.Repositories, objectType string, objectID int64, action, operator, contextStr string) error {
	record := &domain.AuditRecord{
		ObjectType: objectType,
		ObjectID:   objectID,
		Action:     action,
		Operator:   operator,
		Context:    contextStr,
		CreatedAt:  timeNow(),
	}
	return txRepos.Audits.Append(ctx, record)
}

func timeNow() time.Time {
	return time.Now().UTC()
}
