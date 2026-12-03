package main

import (
	"flag"
	"fmt"

	"github.com/stablyai/orca-fleet/internal/agents"
	"github.com/stablyai/orca-fleet/internal/worktree"
)

func main() {
	repo := flag.String("repo", ".", "target git repository path")
	workers := flag.Int("workers", 3, "number of parallel worktree agents")
	agent := flag.String("agent", "claude-code", "agent provider (claude-code, codex, grok, opencode)")
	flag.Parse()

	slots := worktree.PlanSlots("task", *workers)
	plan := agents.BuildPlan(*agent, slots)
	fmt.Printf("orca-fleet repo=%s total=%d\n", *repo, len(plan))
	for _, item := range plan {
		fmt.Println(" ", agents.Describe(item))
	}
}
