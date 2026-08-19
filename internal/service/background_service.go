package service

import (
	"context"
	"fmt"
	"time"

	"github.com/example/seqflow/internal/domain"
)

func (s *Service) CreateBackgroundTask(ctx context.Context, taskType, objectType string, objectID int64) (*domain.BackgroundTask, error) {
	task := &domain.BackgroundTask{
		TaskType:   taskType,
		ObjectType: objectType,
		ObjectID:   objectID,
		Status:     "PENDING",
		Retries:    0,
		MaxRetries: 5,
		NextRunAt:  time.Now().UTC().Add(time.Second * 2),
		LastError:  "",
		CreatedAt:  timeNow(),
		UpdatedAt:  timeNow(),
	}
	if err := s.repos.Background.Create(ctx, task); err != nil {
		return nil, err
	}
	return task, nil
}

func (s *Service) ProcessBackgroundTask(ctx context.Context, task *domain.BackgroundTask) error {
	// 根据任务类型执行业务逻辑，这里模拟补偿或重试
	// 实际应有具体操作，例如重新检查失败状态等
	switch task.TaskType {
	case "REPROCESS_FAILED_QC":
		// 简化：直接更新对象状态或忽略
		return nil
	default:
		return fmt.Errorf("unknown task type: %s", task.TaskType)
	}
}

func (s *Service) RunDueBackgroundTasks(ctx context.Context) {
	tasks, err := s.repos.Background.ListDueTasks(ctx, time.Now().UTC())
	if err != nil {
		return
	}
	for _, task := range tasks {
		// 尝试处理
		err := s.ProcessBackgroundTask(ctx, task)
		if err != nil {
			task.Retries++
			if task.Retries >= task.MaxRetries {
				task.Status = "PERMANENT_FAILED"
				task.LastError = err.Error()
			} else {
				task.Status = "PENDING"
				backoff := time.Duration(task.Retries) * time.Second
				task.NextRunAt = time.Now().UTC().Add(backoff)
				task.LastError = err.Error()
			}
		} else {
			task.Status = "COMPLETED"
			task.LastError = ""
		}
		task.UpdatedAt = time.Now().UTC()
		s.repos.Background.Update(ctx, task)
	}
}

func NewBackgroundWorker(svc *Service, logger interface{}) *BackgroundWorker {
	return &BackgroundWorker{svc: svc, logger: logger}
}

type BackgroundWorker struct {
	svc    *Service
	logger interface{}
}

func (w *BackgroundWorker) Run(ctx context.Context) {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			w.svc.RunDueBackgroundTasks(ctx)
		}
	}
}
