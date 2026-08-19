package domain_test

import (
	"testing"

	"github.com/example/seqflow/internal/domain"
)

func TestSampleStateTransitions(t *testing.T) {
	s := domain.Sample{Status: domain.SampleDraft}
	if err := s.TransitionTo(domain.SamplePending); err != nil {
		t.Fatal(err)
	}
	if s.Status != domain.SamplePending {
		t.Fatalf("expected PENDING, got %s", s.Status)
	}
	if err := s.TransitionTo(domain.SampleProcessing); err != nil {
		t.Fatal(err)
	}
	if err := s.TransitionTo(domain.SampleCompleted); err == nil {
		t.Fatal("expected invalid transition error")
	}
}

func TestLibraryStateTransitions(t *testing.T) {
	l := domain.Library{Status: domain.LibraryDraft}
	if err := l.TransitionTo(domain.LibraryPending); err != nil {
		t.Fatal(err)
	}
	if err := l.TransitionTo(domain.LibraryLigated); err != nil {
		t.Fatal(err)
	}
	if err := l.TransitionTo(domain.LibraryInPool); err == nil {
		t.Fatal("expected invalid transition")
	}
}

func TestCompositeRules(t *testing.T) {
	sample := &domain.Sample{Degradation: ""}
	lib := &domain.Library{}
	qc := &domain.QualityCheck{Concentration: 1.0}
	if err := domain.CompositeRulesForPooling(sample, lib, qc, nil); err == nil {
		t.Fatal("expected degradation missing error")
	}
	sample.Degradation = "low"
	if err := domain.CompositeRulesForPooling(sample, lib, qc, nil); err == nil {
		t.Fatal("expected concentration threshold error")
	}
	qc.Concentration = 10.0
	if err := domain.CompositeRulesForPooling(sample, lib, qc, nil); err != nil {
		t.Fatal(err)
	}
}
