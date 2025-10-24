package game

import (
	"log/slog"
	"sync"
)

type EventProcessor struct {
	GameState  *GameState
	EventQueue chan Event
	WG         *sync.WaitGroup
	Logger     *slog.Logger
}

func NewEventProcessor(gs *GameState, logger *slog.Logger) *EventProcessor {
	return &EventProcessor{
		GameState:  gs,
		EventQueue: make(chan Event, 10),
		WG:         new(sync.WaitGroup),
		Logger:     logger,
	}
}

func (p *EventProcessor) Run() {
	p.Logger.Info("EventProcessor running...")
	// This loop will run until the eventQueue channel is closed
	for event := range p.EventQueue {
		p.ProcessEvent(event)
	}
	p.Logger.Info("EventProcessor shutting down...")
}

func (p *EventProcessor) ProcessEvent(event Event) {
	defer p.WG.Done()

	ctx := &ResolveContext{
		GameState:  p.GameState,
		Logger:     p.Logger,
		SourceCard: event.SourceCard,
		TargetID:   event.TargetID,
	}

	newEvents := event.Ability.Effect.Resolve(ctx)

	for _, newEvent := range newEvents {
		p.Logger.Info("New cascaded event sent")
		p.SubmitEvent(newEvent)
	}
}

func (p *EventProcessor) SubmitEvent(event Event) {
	p.WG.Add(1)
	p.EventQueue <- event
}

func (p *EventProcessor) Wait() {
	p.WG.Wait()
	close(p.EventQueue)
}
