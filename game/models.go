package game

import (
	"fmt"
	"strings"

	"github.com/google/uuid"
)

type Card struct {
	ID        uuid.UUID
	Owner     uuid.UUID
	Name      string
	Abilities []Ability
}

type Zone struct {
	Name  string
	Cards map[uuid.UUID]*Card
}

func NewZone(name string) *Zone {
	return &Zone{
		Name:  name,
		Cards: make(map[uuid.UUID]*Card),
	}
}

func (z *Zone) Add(card *Card) {
	z.Cards[card.ID] = card
}

func (z *Zone) Remove(cardID uuid.UUID) *Card {
	c, ok := z.Cards[cardID]
	if ok {
		delete(z.Cards, cardID)
		return c
	}
	return nil
}

func (z *Zone) Find(cardID uuid.UUID) *Card {
	return z.Cards[cardID]
}

func (z *Zone) String() string {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("  %s:\n", z.Name))
	if len(z.Cards) == 0 {
		sb.WriteString("    (empty)\n")
		return sb.String()
	}
	for _, card := range z.Cards {
		sb.WriteString(fmt.Sprintf("    - %s (%s)\n", card.Name, card.ID))
	}
	return sb.String()
}

type Player struct {
	ID        uuid.UUID
	Name      string
	Hand      *Zone
	Stack     *Zone
	Graveyard *Zone
}

func NewPlayer(id uuid.UUID, name, hand, graveyard, stack string) *Player {
	return &Player{
		ID:        id,
		Name:      name,
		Hand:      NewZone(hand),
		Graveyard: NewZone(graveyard),
		Stack:     NewZone(stack),
	}
}

type GameState struct {
	Players map[uuid.UUID]*Player
}

func (gs *GameState) FindCardInZone(cardID uuid.UUID) (*Card, *Zone) {
	for _, p := range gs.Players {
		if c := p.Hand.Find(cardID); c != nil {
			return c, p.Hand
		}
		if c := p.Stack.Find(cardID); c != nil {
			return c, p.Stack
		}
		if c := p.Graveyard.Find(cardID); c != nil {
			return c, p.Graveyard
		}
	}
	return nil, nil
}

func (gs *GameState) MoveCard(cardID uuid.UUID, toZone *Zone) *Card {
	card, fromZone := gs.FindCardInZone(cardID)
	if fromZone != nil {
		fromZone.Remove(cardID)
	}
	if toZone != nil {
		toZone.Add(card)
	}
	return card
}

func (gs *GameState) String() string {
	var sb strings.Builder
	sb.WriteString("===== Game State =====\n")
	for _, p := range gs.Players {
		sb.WriteString(fmt.Sprintf("Player: %s\n", p.Name))
		sb.WriteString(p.Hand.String())
		sb.WriteString(p.Stack.String())
		sb.WriteString(p.Graveyard.String())
	}
	sb.WriteString("========================\n")
	return sb.String()
}
