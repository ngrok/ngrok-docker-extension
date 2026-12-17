package main

import (
	"golang.ngrok.com/ngrok/v2"
)

// ngrokWrapper provides a concrete implementation of the NgrokSDK interface
type ngrokWrapper struct{}

func (w *ngrokWrapper) NewAgent(agentOpts ...ngrok.AgentOption) (ngrok.Agent, error) {
	return ngrok.NewAgent(agentOpts...)
}
