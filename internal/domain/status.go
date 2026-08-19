package domain

import "fmt"

// 状态机定义

func (s SampleStatus) ValidTransitions() map[SampleStatus]bool {
	switch s {
	case SampleDraft:
		return map[SampleStatus]bool{SamplePending: true, SampleCancelled: true}
	case SamplePending:
		return map[SampleStatus]bool{SampleProcessing: true, SampleCancelled: true}
	case SampleProcessing:
		return map[SampleStatus]bool{SampleReview: true, SampleFailed: true}
	case SampleReview:
		return map[SampleStatus]bool{SampleCompleted: true, SampleFailed: true}
	case SampleCompleted, SampleCancelled, SampleFailed:
		return map[SampleStatus]bool{}
	default:
		return map[SampleStatus]bool{}
	}
}

func (s SampleStatus) CanTransitionTo(next SampleStatus) bool {
	return s.ValidTransitions()[next]
}

func (l LibraryStatus) ValidTransitions() map[LibraryStatus]bool {
	switch l {
	case LibraryDraft:
		return map[LibraryStatus]bool{LibraryPending: true, LibraryCancelled: true}
	case LibraryPending:
		return map[LibraryStatus]bool{LibraryLigated: true, LibraryCancelled: true}
	case LibraryLigated:
		return map[LibraryStatus]bool{LibraryAmplified: true, LibraryFailed: true}
	case LibraryAmplified:
		return map[LibraryStatus]bool{LibraryPurified: true, LibraryFailed: true}
	case LibraryPurified:
		return map[LibraryStatus]bool{LibraryQCCompleted: true, LibraryFailed: true}
	case LibraryQCCompleted:
		return map[LibraryStatus]bool{LibraryInPool: true, LibraryFailed: true}
	case LibraryInPool:
		return map[LibraryStatus]bool{LibraryCompleted: true, LibraryFailed: true}
	case LibraryCompleted, LibraryCancelled, LibraryFailed:
		return map[LibraryStatus]bool{}
	default:
		return map[LibraryStatus]bool{}
	}
}

func (l LibraryStatus) CanTransitionTo(next LibraryStatus) bool {
	return l.ValidTransitions()[next]
}

func (r RunStatus) ValidTransitions() map[RunStatus]bool {
	switch r {
	case RunDraft:
		return map[RunStatus]bool{RunScheduled: true, RunCancelled: true}
	case RunScheduled:
		return map[RunStatus]bool{RunInProgress: true, RunCancelled: true}
	case RunInProgress:
		return map[RunStatus]bool{RunValidated: true, RunFailed: true}
	case RunValidated:
		return map[RunStatus]bool{RunCompleted: true, RunFailed: true}
	case RunCompleted, RunFailed, RunCancelled:
		return map[RunStatus]bool{}
	default:
		return map[RunStatus]bool{}
	}
}

func (r RunStatus) CanTransitionTo(next RunStatus) bool {
	return r.ValidTransitions()[next]
}

func (q QCStatus) ValidTransitions() map[QCStatus]bool {
	switch q {
	case QCPending:
		return map[QCStatus]bool{QCPassed: true, QCFailed: true, QCCancelled: true}
	case QCPassed:
		return map[QCStatus]bool{QCReviewed: true, QCCancelled: true}
	case QCFailed:
		return map[QCStatus]bool{QCReviewed: true, QCCancelled: true}
	case QCReviewed, QCCancelled:
		return map[QCStatus]bool{}
	default:
		return map[QCStatus]bool{}
	}
}

func (q QCStatus) CanTransitionTo(next QCStatus) bool {
	return q.ValidTransitions()[next]
}

func ValidateStateTransition(current, next interface{}) error {
	switch cur := current.(type) {
	case SampleStatus:
		if n, ok := next.(SampleStatus); ok && cur.CanTransitionTo(n) {
			return nil
		}
	case LibraryStatus:
		if n, ok := next.(LibraryStatus); ok && cur.CanTransitionTo(n) {
			return nil
		}
	case RunStatus:
		if n, ok := next.(RunStatus); ok && cur.CanTransitionTo(n) {
			return nil
		}
	case QCStatus:
		if n, ok := next.(QCStatus); ok && cur.CanTransitionTo(n) {
			return nil
		}
	}
	return NewError("STATE_TRANSITION_INVALID", fmt.Sprintf("invalid transition from %v to %v", current, next), nil)
}
