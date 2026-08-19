package service

import (
	"context"

	"github.com/example/seqflow/internal/repository"
)

func (s *Service) LowQCInPools(ctx context.Context, limit, offset int) ([]*repository.LowQCPoolRecord, error) {
	return s.repos.Queries.LowQCInPools(ctx, limit, offset)
}

func (s *Service) AdapterReuse(ctx context.Context, limit, offset int) ([]*repository.AdapterReuseRecord, error) {
	return s.repos.Queries.AdapterReuse(ctx, limit, offset)
}
