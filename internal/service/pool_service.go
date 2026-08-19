package service

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/example/seqflow/internal/domain"
	"github.com/example/seqflow/internal/repository"
)

func (s *Service) CreatePool(ctx context.Context, pool *domain.Pool, idempotencyKey string) error {
	return s.withTransaction(ctx, func(tx *sql.Tx, txRepos *repository.Repositories) error {
		if idempotencyKey != "" {
			idempotencyKey = "pool:create:" + idempotencyKey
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
		pool.Status = "DRAFT"
		pool.Version = 1
		pool.CreatedAt = timeNow()
		pool.UpdatedAt = pool.CreatedAt
		if err := txRepos.Pools.Create(ctx, pool); err != nil {
			return err
		}
		return s.appendAudit(ctx, txRepos, "pool", pool.ID, "CREATE", "operator", fmt.Sprintf("pool_code=%s", pool.PoolCode))
	})
}

func (s *Service) AddLibraryToPool(ctx context.Context, poolID, libraryID int64, volume float64, operator string) error {
	var libraryToUpdate *domain.Library
	err := s.withTransaction(ctx, func(tx *sql.Tx, txRepos *repository.Repositories) error {
		pool, err := txRepos.Pools.GetByID(ctx, poolID)
		if err != nil {
			return err
		}
		if pool.Status != "DRAFT" && pool.Status != "PREPARING" {
			return domain.NewError("POOL_STATUS_INVALID", "混合池状态不允许添加文库", nil)
		}
		lib, err := txRepos.Libraries.GetByID(ctx, libraryID)
		if err != nil {
			return err
		}
		if lib.Status != domain.LibraryQCCompleted {
			return domain.NewError("LIBRARY_NOT_QC_COMPLETED", "文库未完成质检，不能加入混合池", nil)
		}
		// 获取质检结果
		qcs, err := txRepos.QCs.ListByLibraryID(ctx, libraryID)
		if err != nil || len(qcs) == 0 {
			return domain.NewError("QC_NOT_FOUND", "未找到该文库的质检结果", err)
		}
		latestQC := qcs[0]
		// 规则：浓度阈值
		if err := domain.ValidateQCConcentrationForPooling(latestQC); err != nil {
			return err
		}
		// 检查同池接头唯一性
		poolLibs, err := txRepos.Libraries.ListByPoolID(ctx, poolID)
		if err != nil {
			return err
		}
		// 临时设置 poolID 以进行规则校验
		lib.PoolID = &poolID
		poolLibs = append(poolLibs, lib)
		if err := domain.ValidateAdapterUniquenessInPool(poolID, poolLibs); err != nil {
			return err
		}
		// 添加文库到池
		if err := txRepos.Pools.AddLibrary(ctx, poolID, libraryID, volume); err != nil {
			return err
		}
		libraryToUpdate = lib
		return s.appendAudit(ctx, txRepos, "pool", poolID, "ADD_LIBRARY", operator, fmt.Sprintf("library_id=%d", libraryID))
	})
	if err != nil {
		return err
	}

	// 更新文库 pool_id 和状态
	if libraryToUpdate != nil {
		lib := libraryToUpdate
		lib.Status = domain.LibraryInPool
		lib.Version++
		lib.UpdatedAt = timeNow()
		return s.repos.Libraries.Update(ctx, lib, lib.Version-1)
	}
	return nil
}

func (s *Service) PreparePool(ctx context.Context, poolID int64, operator string) error {
	return s.withTransaction(ctx, func(tx *sql.Tx, txRepos *repository.Repositories) error {
		pool, err := txRepos.Pools.GetByID(ctx, poolID)
		if err != nil {
			return err
		}
		if pool.Status != "DRAFT" {
			return domain.NewError("POOL_STATUS_INVALID", "混合池状态不允许制备", nil)
		}
		// 检查池中所有文库浓度
		libs, err := txRepos.Libraries.ListByPoolID(ctx, poolID)
		if err != nil {
			return err
		}
		if len(libs) == 0 {
			return domain.NewError("POOL_EMPTY", "混合池为空，不能制备", nil)
		}
		for _, lib := range libs {
			qcs, err := txRepos.QCs.ListByLibraryID(ctx, lib.ID)
			if err != nil || len(qcs) == 0 {
				return domain.NewError("QC_NOT_FOUND", "文库缺少质检结果", err)
			}
			if err := domain.ValidateQCConcentrationForPooling(qcs[0]); err != nil {
				return err
			}
		}
		pool.Status = "PREPARED"
		pool.Version++
		pool.UpdatedAt = timeNow()
		if err := txRepos.Pools.Update(ctx, pool, pool.Version-1); err != nil {
			return err
		}
		return s.appendAudit(ctx, txRepos, "pool", pool.ID, "PREPARE", operator, "")
	})
}

func (s *Service) RegisterSequencing(ctx context.Context, poolID int64, handoff *domain.SequencingHandoff, operator string) error {
	return s.withTransaction(ctx, func(tx *sql.Tx, txRepos *repository.Repositories) error {
		pool, err := txRepos.Pools.GetByID(ctx, poolID)
		if err != nil {
			return err
		}
		if pool.Status != "PREPARED" {
			return domain.NewError("POOL_STATUS_INVALID", "混合池必须处于 PREPARED 状态才能登记上机", nil)
		}
		pool.Status = "SEQUENCING"
		pool.Version++
		pool.UpdatedAt = timeNow()
		if err := txRepos.Pools.Update(ctx, pool, pool.Version-1); err != nil {
			return err
		}
		handoff.PoolID = poolID
		handoff.HandoffTime = timeNow()
		if err := txRepos.Pools.RecordSequencingHandoff(ctx, handoff); err != nil {
			return err
		}
		return s.appendAudit(ctx, txRepos, "pool", pool.ID, "REGISTER_SEQUENCING", operator, "")
	})
}

func (s *Service) GetPool(ctx context.Context, id int64) (*domain.Pool, error) {
	return s.repos.Pools.GetByID(ctx, id)
}

func (s *Service) ListPools(ctx context.Context, filter map[string]interface{}, limit, offset int) ([]*domain.Pool, error) {
	return s.repos.Pools.List(ctx, filter, limit, offset)
}
