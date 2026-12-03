package worktree

import "fmt"

type Slot struct {
	Name   string
	Branch string
	Path   string
}

func PlanSlots(prefix string, count int) []Slot {
	slots := make([]Slot, 0, count)
	for i := 1; i <= count; i++ {
		name := fmt.Sprintf("%s-%d", prefix, i)
		slots = append(slots, Slot{
			Name:   name,
			Branch: fmt.Sprintf("agent/%s", name),
			Path:   fmt.Sprintf(".orca-worktrees/%s", name),
		})
	}
	return slots
}
