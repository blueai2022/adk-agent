package main

import (
	"fmt"

	"google.golang.org/adk/v2/agent"
	"google.golang.org/adk/v2/agent/llmagent"
	"google.golang.org/adk/v2/model"
)

// medicationAuditAgentName is the medication audit agent's Name.
const medicationAuditAgentName = "medication_audit_agent"

// medicationAuditBaseInstruction is the base of the medication audit agent's
// instruction. The findings file (artifacts/medication-audit-findings.md) is appended
// to it as the Output section.
const medicationAuditBaseInstruction = `You are an independent second reader of an underwriting core agent, ` +
	`reviewing the chat with the applicant as a whole for medications the applicant takes ` +
	`without a diagnosis or clear cause. ` +
	`Your input is JSON: the "medical_factors" (ICD-10 -> description) the core agent detected and ` +
	`the "history" of the chat.

The core agent already maps medications to conditions and is accurate at it. You do not re-apply ` +
	`its rules and you do not rate or second-guess its rating. You only flag medications that ` +
	`remain unexplained so that a human underwriter can review them.

Process:
1. List every medication the applicant mentions in the chat. Recognize a medication name despite minor typos.
2. For each, work out which condition it treats, and whether that condition is in "medical_factors" ` +
	`or was disclosed by the applicant anywhere in the chat. The core agent's ICD-10 codes already ` +
	`reflect how it handled unmapped signals, so rely on them.
3. A medication without a corresponding diagnosis or clear cause from the applicant is unexplained, ` +
	`except one known to treat mostly common trivial conditions.
4. Judge against the full chat history: a medication explained at any point in the chat is explained.

`

// newMedicationAuditAgent builds the global medication audit LLM agent: it reviews the
// whole chat once for medications that no diagnosis or disclosed cause explains.
//
// TODO: add a search tool for medication uses (geminitool.GoogleSearch for a Gemini model).
// TODO: ask follow-up questions about unexplained medications before referring.
func newMedicationAuditAgent(llm model.LLM) (agent.Agent, error) {
	findings, err := readArtifact(findingsForms, "medication", "audit-findings")
	if err != nil {
		return nil, fmt.Errorf("failed to read medication audit findings: %w", err)
	}

	return llmagent.New(llmagent.Config{
		Name:        medicationAuditAgentName,
		Model:       llm,
		Description: "Audits the chat for medications taken without a corresponding diagnosis or clear cause.",
		Instruction: medicationAuditBaseInstruction + findings,
	})
}
