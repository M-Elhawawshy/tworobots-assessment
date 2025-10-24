package game

import (
	"log/slog"

	"github.com/google/uuid"
)

type TriggerType string

const (
	TriggerTypeInstant     TriggerType = "INSTANT"
	TriggerTypeOnDestroyed TriggerType = "ON_DESTROYED"
)

type Event struct {
	Ability    Ability
	SourceCard *Card
	TargetID   uuid.UUID
}

type ResolveContext struct {
	GameState  *GameState
	Logger     *slog.Logger
	SourceCard *Card
	TargetID   uuid.UUID
}

type Effect interface {
	Resolve(ctx *ResolveContext) []Event
}

type Ability struct {
	Trigger TriggerType
	Effect  Effect
}

type DestroyAllCardsEffect struct {
	PlayerID uuid.UUID
}

func (obj *DestroyAllCardsEffect) Resolve(ctx *ResolveContext) []Event {
	// iterate over all enemy player's stack cards and try to destroy them
	ctx.Logger.Info("DestroyAllCardsEffect is starting...")
	enemyPlayer := ctx.GameState.Players[ctx.TargetID]

	cardsToDestroy := make([]*Card, 0, len(enemyPlayer.Stack.Cards))
	for _, card := range enemyPlayer.Stack.Cards {
		cardsToDestroy = append(cardsToDestroy, card)
	}

	triggeredEvents := make([]Event, 0)
	// destroy cards and check for post destroy trigger events
	for _, card := range cardsToDestroy {
		ctx.Logger.Info("Destroying card", "card", card.Name, "cardID", card.ID)
		ctx.GameState.MoveCard(card.ID, enemyPlayer.Graveyard)

		for _, ability := range card.Abilities {
			if ability.Trigger == TriggerTypeOnDestroyed {
				triggeredEvents = append(triggeredEvents, Event{
					Ability:    ability,
					SourceCard: card,
				})
			}
		}
	}

	// send the used card into the graveyard
	sourceOwner := ctx.GameState.Players[ctx.SourceCard.Owner]
	ctx.GameState.MoveCard(ctx.SourceCard.ID, sourceOwner.Graveyard)
	ctx.Logger.Info("DestroyAllCardsEffect has finished.")
	return triggeredEvents
}

type SalvageEffect struct {
}

func (obj *SalvageEffect) Resolve(ctx *ResolveContext) []Event {
	ctx.Logger.Info("SalvageEffect is starting...")
	owner := ctx.GameState.Players[ctx.SourceCard.Owner]
	ctx.GameState.MoveCard(ctx.SourceCard.ID, owner.Hand)
	ctx.Logger.Info("SalvageEffect has finished.")
	return nil
}
