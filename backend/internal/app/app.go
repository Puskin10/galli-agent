package app

import (
	"context"

	"github.com/Puskin10/Galli-Agent/backend/config"

	"github.com/Puskin10/Galli-Agent/backend/internal/ai/gemini"

	decisionsummary "github.com/Puskin10/Galli-Agent/backend/internal/decisionengine/summary"

	decisionengine "github.com/Puskin10/Galli-Agent/backend/internal/decisionengine"
	"github.com/Puskin10/Galli-Agent/backend/internal/decisionengine/framework"
	"github.com/Puskin10/Galli-Agent/backend/internal/decisionengine/models"

	fulfillmentagent "github.com/Puskin10/Galli-Agent/backend/internal/decisionengine/agents/fulfillment"
	partneragent "github.com/Puskin10/Galli-Agent/backend/internal/decisionengine/agents/partner"
	riskagent "github.com/Puskin10/Galli-Agent/backend/internal/decisionengine/agents/risk"
	routeagent "github.com/Puskin10/Galli-Agent/backend/internal/decisionengine/agents/route"
	summaryagent "github.com/Puskin10/Galli-Agent/backend/internal/decisionengine/agents/summary"
	trafficagent "github.com/Puskin10/Galli-Agent/backend/internal/decisionengine/agents/traffic"
	weatheragent "github.com/Puskin10/Galli-Agent/backend/internal/decisionengine/agents/weather"

	fulfillmenttool "github.com/Puskin10/Galli-Agent/backend/internal/decisionengine/tools/fulfillment"
	partnertool "github.com/Puskin10/Galli-Agent/backend/internal/decisionengine/tools/partner"
	risktool "github.com/Puskin10/Galli-Agent/backend/internal/decisionengine/tools/risk"
	routetool "github.com/Puskin10/Galli-Agent/backend/internal/decisionengine/tools/route"
	summarytool "github.com/Puskin10/Galli-Agent/backend/internal/decisionengine/tools/summary"
	traffictool "github.com/Puskin10/Galli-Agent/backend/internal/decisionengine/tools/traffic"
	weathertool "github.com/Puskin10/Galli-Agent/backend/internal/decisionengine/tools/weather"

	"github.com/Puskin10/Galli-Agent/backend/internal/delivery"
	fulfillmentdomain "github.com/Puskin10/Galli-Agent/backend/internal/fulfillment"
	"github.com/Puskin10/Galli-Agent/backend/internal/partner"
	"github.com/Puskin10/Galli-Agent/backend/internal/spatial/routing"
	"github.com/Puskin10/Galli-Agent/backend/internal/traffic"
	"github.com/Puskin10/Galli-Agent/backend/internal/weather"
)

type App struct {
	engine        *decisionengine.Engine
	geminiService *gemini.Service
}

type AnalysisResult struct {
	State              models.DecisionEngineState
	Report             models.DeliveryIntelligenceReport
	OperationalSummary decisionsummary.OperationalSummary
	AIExplanation      string
}

func New(cfg *config.Config) *App {

	provider := routing.NewOpenRouteServiceProvider(
		cfg.OpenRouteServiceAPIKey,
		cfg.OpenRouteServiceBaseURL,
	)

	routingService := routing.NewService(provider)

	weatherProvider := weather.NewOpenWeatherProvider(
		cfg.OpenWeatherAPIKey,
		cfg.OpenWeatherBaseURL,
	)

	weatherService := weather.NewService(
		weatherProvider,
	)

	trafficProvider := traffic.NewTomTomProvider(
		cfg.TomTomAPIKey,
		cfg.TomTomBaseURL,
	)

	trafficService := traffic.NewService(
		trafficProvider,
	)

	partnerRepository := partner.NewRepository()
	partnerService := partner.NewService(partnerRepository)

	fulfillmentRepository := fulfillmentdomain.NewRepository()
	fulfillmentService := fulfillmentdomain.NewService(fulfillmentRepository)
	fulfillmentScorer := fulfillmentdomain.NewScorer()

	routeTool := routetool.NewTool(routingService)

	weatherTool := weathertool.NewTool(
		weatherService,
	)

	trafficTool := traffictool.NewTool(
		trafficService,
	)

	riskTool := risktool.NewTool()

	partnerTool := partnertool.NewTool(
		partnerService,
	)

	summaryTool := summarytool.NewTool()

	fulfillmentTool := fulfillmenttool.NewTool(
		fulfillmentService,
		fulfillmentScorer,
	)

	fulfillmentAgent := fulfillmentagent.NewFulfillmentAgent(
		fulfillmentTool,
	)

	routeAgent := routeagent.NewRouteAgent(
		routeTool,
	)

	weatherAgent := weatheragent.NewWeatherAgent(
		weatherTool,
	)

	trafficAgent := trafficagent.NewTrafficAgent(
		trafficTool,
	)

	riskAgent := riskagent.NewRiskAgent(
		riskTool,
	)

	partnerAgent := partneragent.NewPartnerAgent(
		partnerTool,
	)

	summaryAgent := summaryagent.NewSummaryAgent(
		summaryTool,
	)

	engine := decisionengine.New()

	if err := engine.Register(
		fulfillmentAgent,
	); err != nil {
		panic(err)
	}

	if err := engine.Register(
		routeAgent,
		framework.DependsOn(fulfillmentAgent.Name()),
	); err != nil {
		panic(err)
	}

	if err := engine.Register(
		weatherAgent,
	); err != nil {
		panic(err)
	}

	if err := engine.Register(
		trafficAgent,
		framework.DependsOn(routeAgent.Name()),
	); err != nil {
		panic(err)
	}

	if err := engine.Register(
		riskAgent,
		framework.DependsOn(
			routeAgent.Name(),
			weatherAgent.Name(),
			trafficAgent.Name(),
		),
	); err != nil {
		panic(err)
	}

	if err := engine.Register(
		partnerAgent,
		framework.DependsOn(riskAgent.Name()),
	); err != nil {
		panic(err)
	}

	if err := engine.Register(
		summaryAgent,
		framework.DependsOn(
			fulfillmentAgent.Name(),
			routeAgent.Name(),
			weatherAgent.Name(),
			trafficAgent.Name(),
			riskAgent.Name(),
			partnerAgent.Name(),
		),
	); err != nil {
		panic(err)
	}

	geminiClient, err := gemini.NewClient(
		cfg.GeminiAPIKey,
		cfg.GeminiModel,
	)
	if err != nil {
		panic(err)
	}

	geminiService := gemini.NewService(
		geminiClient,
	)

	return &App{
		engine:        engine,
		geminiService: geminiService,
	}
}

func (a *App) AnalyseDelivery(
	ctx context.Context,
	deliveryRequest delivery.Delivery,
) (models.DecisionEngineState, error) {

	agentContext := &framework.AgentContext{
		Context:  ctx,
		Delivery: deliveryRequest,
	}

	err := a.engine.Run(agentContext)
	if err != nil {
		return models.DecisionEngineState{}, err
	}

	return agentContext.DecisionEngineState, nil
}

func (a *App) AnalyseDeliveryWithAI(
	ctx context.Context,
	deliveryRequest delivery.Delivery,
) (AnalysisResult, error) {

	state, err := a.AnalyseDelivery(
		ctx,
		deliveryRequest,
	)

	if err != nil {
		return AnalysisResult{}, err
	}

	result := AnalysisResult{
		State:  state,
		Report: state.DeliveryIntelligenceReport,
	}

	operationalSummary := decisionsummary.Build(
		state.DeliveryIntelligenceReport,
		state.RouteAnalysis,
		state.WeatherAnalysis,
		state.TrafficAnalysis,
		state.RiskAnalysis,
		state.PartnerAnalysis,
	)

	result.OperationalSummary = operationalSummary

	if a.geminiService != nil {

		geminiContext := gemini.Context{
			Report:  state.DeliveryIntelligenceReport,
			Route:   state.RouteAnalysis,
			Weather: state.WeatherAnalysis,
			Traffic: state.TrafficAnalysis,
			Risk:    state.RiskAnalysis,
			Partner: state.PartnerAnalysis,
			OperationalSummary: decisionsummary.Format(
				operationalSummary,
			),
		}

		explanation, err := a.geminiService.GenerateDeliveryExplanation(
			ctx,
			geminiContext,
		)

		if err != nil {
			println("Gemini Error:", err.Error())
		} else {
			result.AIExplanation = explanation
		}
	}

	return result, nil
}
