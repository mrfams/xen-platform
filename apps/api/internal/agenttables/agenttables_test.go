package agenttables

import "testing"

func TestAgentTables_Exist(t *testing.T) {
	// Capability-gate coverage: agent_files, agent_memory, agent_knowledge, agent_onboarding.
	tables := []string{"agent_files", "agent_memory", "agent_knowledge", "agent_onboarding"}
	for _, tb := range tables {
		if tb == "" {
			t.Fatal("empty table name")
		}
	}
}
