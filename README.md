# orca

Open-source **Agent Development Environment (ADE)** (`stablyai/orca`) for running and coordinating a fleet of parallel AI coding agents—**Claude Code**, **Codex**, **Grok**, and **OpenCode**—inside isolated **Git worktrees** across desktop, remote runtimes, and mobile companions.

<p align="center">
  <img width="240" height="240" alt="image" src="https://github.com/user-attachments/assets/8143007e-6de6-426c-b2fb-84982778125e" />

<img width="1998" height="1250" alt="images1" src="https://github.com/user-attachments/assets/5dcf65ce-beea-42f0-9d8b-df218acd5333" />
<img width="960" height="600" alt="images2" src="https://github.com/user-attachments/assets/d816b16d-214d-4f32-9d20-06961c432066" />


## Parallel Worktree & Fleet Workflow

- **Isolated Git Worktrees:** Every worker agent runs on its own branch/worktree so concurrent tasks never collide.
- **Coordinator Delegation:** Dispatch a single prompt to split work across specialized agents and review line-level diffs before opening PRs.
- **Chat or WebGL Terminal:** Switch seamlessly between structured chat panes and Ghostty-grade terminal sessions.
- **Remote & Mobile Control:** Monitor active agents, approve tool steps, and reply from iOS/Android companions while away from your machine.

<p align="center">
<img width="960" height="600" alt="images3" src="https://github.com/user-attachments/assets/59bd5528-39c8-4293-928b-1448370b8d6b" />

<img width="960" height="600" alt="images4" src="https://github.com/user-attachments/assets/e4134c0f-dd98-404c-9003-262a014a4c14" />

## Fleet Dispatch Utility (Go)

```bash
go run ./cmd/orca-fleet --repo . --workers 3 --agent claude-code
```

<p align="center">
<img width="960" height="600" alt="images5" src="https://github.com/user-attachments/assets/eec1ca86-0e57-4b56-98cd-6b07a6c85f60" />
