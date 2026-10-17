---
description: Smoke-test the running app — boot server, hit routes, fire a demo turn, tear down.
---

Run the repo's verification harness end-to-end and report the output. Use this
before and after any change to templates, handlers, or routes:

```powershell
pwsh -NoProfile -File scripts/verify.ps1 $ARGUMENTS
```

Flags understood by the script: `-SkipDemo` (skip the POST /demo/turn check,
use when you know the LLM backend is unavailable and want only route checks),
`-TimeoutSeconds <n>` (server boot timeout, default 90).

If any check FAILs, investigate the failing response before proposing a fix —
the script stops the server itself, so there is no running instance to poll.
The script refuses to run when the configured port is already occupied; if it
says so, ask the user to stop their instance rather than killing their process.

Report the full script output to the user, then state whether the change under
test appears healthy.
