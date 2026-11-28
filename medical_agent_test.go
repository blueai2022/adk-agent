package main

import (
	"reflect"
	"strings"
	"testing"

	"google.golang.org/adk/v2/workflow"
)

func TestMedicalAuditInput(t *testing.T) {
	resp := &CoreAgentResponse{
		MedicalFactors: map[string]string{"J00": "common cold"},
		History:        []Turn{{Role: "user", Message: "I have a cold"}},
	}

	got := medicalAuditInput(resp)
	want := MedicalAuditInput{MedicalFactors: resp.MedicalFactors, History: resp.History}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("medicalAuditInput() = %+v, want %+v", got, want)
	}

	if got := medicalAuditInput(nil); !reflect.DeepEqual(got, MedicalAuditInput{}) {
		t.Errorf("medicalAuditInput(nil) = %+v, want zero value", got)
	}
}

func TestNewMedicalAuditAgentWiring(t *testing.T) {
	a, err := newMedicalAuditAgent(nil)
	if err != nil {
		t.Fatal(err)
	}
	if a.Name() != medicalAuditAgentName {
		t.Errorf("agent name = %q, want %q", a.Name(), medicalAuditAgentName)
	}

	if _, err := workflow.NewAgentNodeTyped[MedicalAuditInput, TrivialConditionVerdict](a, workflow.NodeConfig{}); err != nil {
		t.Fatal(err)
	}
}

func TestNewMedicationAuditAgentWiring(t *testing.T) {
	a, err := newMedicationAuditAgent(nil)
	if err != nil {
		t.Fatal(err)
	}
	if a.Name() != medicationAuditAgentName {
		t.Errorf("agent name = %q, want %q", a.Name(), medicationAuditAgentName)
	}

	if _, err := workflow.NewAgentNodeTyped[MedicalAuditInput, MedicationVerdict](a, workflow.NodeConfig{}); err != nil {
		t.Fatal(err)
	}
}

func TestMedicationAuditFindingsArtifact(t *testing.T) {
	findings, err := readArtifact(findingsForms, "medication", "audit-findings")
	if err != nil {
		t.Fatal(err)
	}
	for _, field := range []string{`"medications"`, `"explained"`, `"treats_trivial_mostly"`} {
		if !strings.Contains(findings, field) {
			t.Errorf("medication audit findings missing the %s answer field", field)
		}
	}
}

func TestMedicalAuditFindingsArtifact(t *testing.T) {
	// readArtifact resolves "medical" against the same *-audit-findings.md glob
	// the per-factor findings use, so the file must exist under that name.
	findings, err := readArtifact(findingsForms, "medical", "audit-findings")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(findings, `"trivial"`) {
		t.Error("medical audit findings missing the per-factor \"trivial\" answer")
	}
	for _, unwanted := range []string{"overwhelming_medical_info", "medical_research"} {
		if strings.Contains(findings, unwanted) {
			t.Errorf("medical audit findings should not cover %q (now medical_safety_agent's job)", unwanted)
		}
	}
}
