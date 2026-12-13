package party_state

import "github.com/bradhannah/UltimaVRedux/internal/references"

// equipmentStock is the party's equipment stacks with a lasting record of every
// kind the party has held. The record only grows: selling, losing or using up
// the last of a kind leaves it remembered. It informs presentation (which kinds
// the Armory lists) and never decides a gameplay outcome.
//
// The stock methods below shadow the embedded stack methods the game uses to
// add equipment, so every such caller also records its kind. A save records
// whatever is held when it is written as well (PartyState.HeldEquipmentKinds).
type equipmentStock struct {
	inventoryQuantities[references.Equipment, *ItemQuantitySmall]

	held map[references.Equipment]struct{}
}

func newEquipmentStock() equipmentStock {
	return equipmentStock{
		inventoryQuantities: newInventoryQuantities[references.Equipment, *ItemQuantitySmall](),
		held:                make(map[references.Equipment]struct{}),
	}
}

// IncrementByOne adds one of the kind and remembers it.
func (s *equipmentStock) IncrementByOne(equipment references.Equipment) {
	s.inventoryQuantities.IncrementByOne(equipment)
	s.rememberStocked(equipment)
}

// IncrementBy adds to the kind's stack and remembers it.
func (s *equipmentStock) IncrementBy(equipment references.Equipment, incBy uint16) {
	s.inventoryQuantities.IncrementBy(equipment, incBy)
	s.rememberStocked(equipment)
}

// Set replaces the kind's quantity and remembers it when any is stocked.
func (s *equipmentStock) Set(equipment references.Equipment, quantity uint16) {
	s.inventoryQuantities.Set(equipment, quantity)
	s.rememberStocked(equipment)
}

func (s *equipmentStock) rememberStocked(equipment references.Equipment) {
	if s.Get(equipment) > 0 {
		s.Remember(equipment)
	}
}

// Remember records a kind the party holds outside the shared stock, such as an
// item a member has readied. Values that are not equipment are ignored, so a
// caller may pass an empty slot.
func (s *equipmentStock) Remember(equipment references.Equipment) {
	if equipment < references.LeatherHelm || equipment > references.Ankh {
		return
	}
	if s.held == nil {
		s.held = make(map[references.Equipment]struct{})
	}
	s.held[equipment] = struct{}{}
}

// EverHeld reports whether the kind is remembered. PartyState.HasHeldEquipment
// also counts what the party holds now.
func (s *equipmentStock) EverHeld(equipment references.Equipment) bool {
	_, held := s.held[equipment]

	return held
}
