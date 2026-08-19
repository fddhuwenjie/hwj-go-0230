package audit

// 审计辅助
import "time"

func Now() time.Time {
	return time.Now().UTC()
}
