package main

import (
	"cardgame/game"
	"log/slog"
	"os"

	"github.com/google/uuid"
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		AddSource: true,
	}))

	player1 := game.NewPlayer(uuid.New(), "Player1", "Hand", "Graveyard", "Stack")
	player2 := game.NewPlayer(uuid.New(), "Player2", "Hand", "Graveyard", "Stack")

	cardB := &game.Card{
		ID:    uuid.New(),
		Owner: player2.ID,
		Name:  "Dummy Card",
		Abilities: []game.Ability{
			{
				Trigger: game.TriggerTypeOnDestroyed,
				Effect:  &game.SalvageEffect{},
			},
		},
	}

	cardA := &game.Card{
		ID:    uuid.New(),
		Owner: player1.ID,
		Name:  "Destroyer Card",
		Abilities: []game.Ability{
			{
				Trigger: game.TriggerTypeInstant,
				Effect: &game.DestroyAllCardsEffect{
					player2.ID,
				},
			},
		},
	}

	gs := &game.GameState{Players: map[uuid.UUID]*game.Player{player1.ID: player1, player2.ID: player2}}

	player1.Hand.Add(cardA)
	player2.Stack.Add(cardB)

	logger.Info("---Initial game state---")
	logger.Info(gs.String())

	proc := game.NewEventProcessor(gs, logger)
	go proc.Run()

	initialEvent := game.Event{
		Ability:    cardA.Abilities[0],
		SourceCard: cardA,
		TargetID:   player2.ID,
	}

	proc.SubmitEvent(initialEvent)

	proc.Wait()

	logger.Info("---Finished game state---")
	logger.Info(gs.String())
}
