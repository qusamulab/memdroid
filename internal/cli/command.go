package cli

import "memdroid/internal/app"

// Each action keeps its original target for the lifetime of its prompts.
type cmd struct {
	*Console
	app.Target
}

type action func(*cmd)

func attached(fn action) action {
	return func(c *cmd) {
		if c.PID == 0 {
			c.println("No process attached")
			return
		}
		fn(c)
	}
}

func withSession(fn action) action {
	return func(c *cmd) {
		if c.Session == nil || !c.Session.HasCandidates() {
			c.println("No active search session. Run Search first.")
			return
		}
		fn(c)
	}
}
