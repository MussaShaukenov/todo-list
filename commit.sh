#!/bin/bash
cd /worktrees/019f7e5e-7791-71d7-8cf8-9c160a4af057
git add -A
git config user.name "BCC Agentic Platform"
git config user.email "agentic-platform@bcchub.kz"
git commit -m "feat: Define Todo entity and add database migration"
echo "Commit SHA:"
git rev-parse HEAD
echo "Git status:"
git status
