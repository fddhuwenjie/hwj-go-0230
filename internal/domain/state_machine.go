package domain

// 状态机辅助方法

func (s *Sample) TransitionTo(next SampleStatus) error {
	if err := ValidateStateTransition(s.Status, next); err != nil {
		return err
	}
	s.Status = next
	return nil
}

func (l *Library) TransitionTo(next LibraryStatus) error {
	if err := ValidateStateTransition(l.Status, next); err != nil {
		return err
	}
	l.Status = next
	return nil
}

func (r *AmplificationRun) TransitionTo(next RunStatus) error {
	if err := ValidateStateTransition(r.Status, next); err != nil {
		return err
	}
	r.Status = next
	return nil
}

func (q *QualityCheck) TransitionTo(next QCStatus) error {
	if err := ValidateStateTransition(q.Status, next); err != nil {
		return err
	}
	q.Status = next
	return nil
}
