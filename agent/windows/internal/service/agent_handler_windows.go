//go:build windows

package service

import (
	"context"

	"rukiq/agent/pkg/logger"
	"golang.org/x/sys/windows/svc"
)

type agentHandler struct {
	agent *Agent
	log   *logger.Logger
}

// NewAgentHandler returns an SCM handler for the agent.
func NewAgentHandler(agent *Agent, log *logger.Logger) svc.Handler {
	return &agentHandler{agent: agent, log: log}
}

func (h *agentHandler) Execute(args []string, r <-chan svc.ChangeRequest, s chan<- svc.Status) (bool, uint32) {
	const cmdsAccepted = svc.AcceptStop | svc.AcceptShutdown
	s <- svc.Status{State: svc.StartPending}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	errCh := make(chan error, 1)
	go func() {
		errCh <- h.agent.Run(ctx)
	}()

	s <- svc.Status{State: svc.Running, Accepts: cmdsAccepted}

	for {
		select {
		case c := <-r:
			switch c.Cmd {
			case svc.Interrogate:
				s <- c.CurrentStatus
			case svc.Stop, svc.Shutdown:
				s <- svc.Status{State: svc.StopPending}
				cancel()
				<-errCh
				s <- svc.Status{State: svc.Stopped}
				return false, 0
			default:
				h.log.Error("unexpected service control", "cmd", c.Cmd)
			}
		case err := <-errCh:
			if err != nil && ctx.Err() == nil {
				h.log.Error("agent run failed", "err", err)
			}
			s <- svc.Status{State: svc.Stopped}
			return false, 0
		}
	}
}
