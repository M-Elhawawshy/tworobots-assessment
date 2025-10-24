package game

import (
	"log/slog"
	"os"
	"testing"

	"github.com/google/uuid"
)

func TestGameLoop(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		AddSource: true,
	}))

	player1 := NewPlayer(uuid.New(), "Player1", "Hand", "Graveyard", "Stack")
	player2 := NewPlayer(uuid.New(), "Player2", "Hand", "Graveyard", "Stack")

	cardB := &Card{
		ID:    uuid.New(),
		Owner: player2.ID,
		Name:  "Dummy Card",
		Abilities: []Ability{
			{
				Trigger: TriggerTypeOnDestroyed,
				Effect:  &SalvageEffect{},
			},
		},
	}

	cardA := &Card{
		ID:    uuid.New(),
		Owner: player1.ID,
		Name:  "Destroyer Card",
		Abilities: []Ability{
			{
				Trigger: TriggerTypeInstant,
				Effect: &DestroyAllCardsEffect{
					player2.ID,
				},
			},
		},
	}

	gs := &GameState{Players: map[uuid.UUID]*Player{player1.ID: player1, player2.ID: player2}}

	player1.Hand.Add(cardA)
	player2.Stack.Add(cardB)

	logger.Info("---Initial game state---")
	logger.Info(gs.String())

	proc := NewEventProcessor(gs, logger)
	go proc.Run()

	initialEvent := Event{
		Ability:    cardA.Abilities[0],
		SourceCard: cardA,
		TargetID:   player2.ID,
	}

	proc.SubmitEvent(initialEvent)

	proc.Wait()

	logger.Info("---Finished game state---")
	logger.Info(gs.String())

	if _, ok := player1.Graveyard.Cards[cardA.ID]; !ok {
		t.Errorf("Expected Card A to be in P1 Graveyard, but it wasn't.")
	}
	if _, ok := player1.Hand.Cards[cardA.ID]; ok {
		t.Errorf("Expected Card A to be removed from P1 Hand, but it's still there.")
	}

	// 2. Check Card B: It should be in Player 2's Hand (destroyed, then salvaged)
	if _, ok := player2.Hand.Cards[cardB.ID]; !ok {
		t.Errorf("Expected Card B to be in P2 Hand, but it wasn't.")
	}
	if _, ok := player2.Graveyard.Cards[cardB.ID]; ok {
		t.Errorf("Expected Card B to be removed from P2 Graveyard, but it's still there.")
	}
	if _, ok := player2.Stack.Cards[cardB.ID]; ok {
		t.Errorf("Expected Card B to be removed from P2 Stack, but it's still there.")
	}
}
