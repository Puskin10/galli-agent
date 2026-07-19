package decisionengine

import (
	"github.com/Puskin10/Galli-Agent/backend/internal/decisionengine/framework"
	"github.com/Puskin10/Galli-Agent/backend/internal/logger"
)

type Engine struct {
	workflow *framework.Workflow
	executor *framework.Executor
}

func New() *Engine {
	return &Engine{
		workflow: framework.NewWorkflow(),
		executor: framework.NewExecutor(),
	}
}

func (e *Engine) Register(
	agent framework.Agent,
	dependencies ...framework.Dependency,
) error {

	return e.workflow.Register(
		agent,
		dependencies...,
	)
}

func (e *Engine) Run(
	ctx *framework.AgentContext,
) error {

	logger.Log(
		logger.Engine,
		"Starting Decision Engine",
	)

	err := e.workflow.Execute(
		e.executor,
		ctx,
	)

	if err != nil {

		logger.Log(
			logger.Engine,
			"Decision Engine failed",
		)

		return err
	}

	logger.Log(
		logger.Engine,
		"Decision Engine completed successfully",
	)

	return nil
}
