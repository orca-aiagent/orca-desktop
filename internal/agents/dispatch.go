package agents

import (
	"fmt"
	"github.com/stablyai/orca-fleet/internal/worktree"
)

type Assignment struct {
	Agent string
	Slot  worktree.Slot
}

func BuildPlan(agent string, slots []worktree.Slot) []Assignment {
	out := make([]Assignment, 0, len(slots))
	for _, s := range slots {
		out = append(out, Assignment{Agent: agent, Slot: s})
	}
	return out
}

func Describe(a Assignment) string {
	return fmt.Sprintf("worker=%s agent=%s branch=%s dir=%s", a.Slot.Name, a.Agent, a.Slot.Branch, a.Slot.Path)
}
