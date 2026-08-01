package domain_test

import (
	"testing"

	"github.com/Arozaa/taskflow-pro/internal/domain"
)

// TestTaskStatusMachine verifies that the state machine allows only valid transitions.
// This is a table-driven test — the Go idiomatic way to test many related cases.
func TestTaskStatusMachine(t *testing.T) {
	tests := []struct {
		from     domain.TaskStatus
		to       domain.TaskStatus
		expected bool
	}{
		// Valid transitions
		{domain.TaskStatusBacklog, domain.TaskStatusTodo, true},
		{domain.TaskStatusTodo, domain.TaskStatusInProgress, true},
		{domain.TaskStatusInProgress, domain.TaskStatusInReview, true},
		{domain.TaskStatusInReview, domain.TaskStatusDone, true},
		{domain.TaskStatusDone, domain.TaskStatusTodo, true},         // reopen
		{domain.TaskStatusCancelled, domain.TaskStatusBacklog, true}, // reopen

		// Invalid transitions
		{domain.TaskStatusBacklog, domain.TaskStatusDone, false},        // skip steps
		{domain.TaskStatusTodo, domain.TaskStatusDone, false},           // skip steps
		{domain.TaskStatusDone, domain.TaskStatusInProgress, false},     // go backwards (except reopen)
		{domain.TaskStatusInProgress, domain.TaskStatusBacklog, false},  // go backwards
	}

	for _, tc := range tests {
		t.Run(string(tc.from)+"->"+string(tc.to), func(t *testing.T) {
			got := tc.from.CanTransitionTo(tc.to)
			if got != tc.expected {
				t.Errorf(
					"CanTransitionTo(%q -> %q): expected %v, got %v",
					tc.from, tc.to, tc.expected, got,
				)
			}
		})
	}
}

// TestWorkspaceRolePermissions verifies that role-based permission helpers
// return the correct values for each role.
func TestWorkspaceRolePermissions(t *testing.T) {
	tests := []struct {
		role            domain.WorkspaceRole
		canManageMembers bool
		canManageProjects bool
	}{
		{domain.WorkspaceRoleOwner, true, true},
		{domain.WorkspaceRoleAdmin, true, true},
		{domain.WorkspaceRoleMember, false, true},
		{domain.WorkspaceRoleViewer, false, false},
	}

	for _, tc := range tests {
		t.Run(string(tc.role), func(t *testing.T) {
			if got := tc.role.CanManageMembers(); got != tc.canManageMembers {
				t.Errorf("role %q CanManageMembers(): expected %v, got %v", tc.role, tc.canManageMembers, got)
			}
			if got := tc.role.CanManageProjects(); got != tc.canManageProjects {
				t.Errorf("role %q CanManageProjects(): expected %v, got %v", tc.role, tc.canManageProjects, got)
			}
		})
	}
}
