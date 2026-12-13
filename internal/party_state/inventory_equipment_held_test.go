package party_state

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bradhannah/UltimaVRedux/internal/references"
)

func TestEquipmentStockRemembersEveryKindItHasStocked(t *testing.T) {
	inventory := NewInventory()

	inventory.Equipment.IncrementBy(references.Dagger, 2)
	require.True(t, inventory.Equipment.DecrementBy(references.Dagger, 2))
	inventory.Equipment.IncrementByOne(references.Sling)
	inventory.Equipment.Set(references.Crossbow, 3)
	inventory.Equipment.Set(references.LongSword, 0)
	inventory.Equipment.Remember(references.NoEquipment)

	assert.Zero(t, inventory.Equipment.Get(references.Dagger))
	assert.True(t, inventory.Equipment.EverHeld(references.Dagger), "a kind stays remembered after the last one goes")
	assert.True(t, inventory.Equipment.EverHeld(references.Sling))
	assert.True(t, inventory.Equipment.EverHeld(references.Crossbow))
	assert.False(t, inventory.Equipment.EverHeld(references.LongSword), "setting a kind to none does not stock it")
	assert.False(t, inventory.Equipment.EverHeld(references.NoEquipment), "an empty slot is not equipment")
	assert.False(t, inventory.Equipment.EverHeld(references.Ankh))
}

func TestPartyRemembersWhatItsMembersHaveReadied(t *testing.T) {
	var roster [NRosterSlots]*PlayerCharacter
	roster[0] = heldEquipmentTestCharacter("Avatar", PartyMapActive, references.Dagger)
	roster[1] = heldEquipmentTestCharacter("Iolo", PartyMapUnrecruited, references.Crossbow)
	roster[2] = heldEquipmentTestCharacter("Julia", PartyMapAtInn(references.Britain), references.Sling)
	roster[3] = heldEquipmentTestCharacter("Gwenno", PartyMapUnrecruited, references.Bow)
	party := NewPartyStateFromRoster(roster)

	assert.True(t, party.HasHeldEquipment(references.Dagger))
	assert.False(t, party.HasHeldEquipment(references.Crossbow), "a companion who has not joined is not the party")
	assert.False(t, party.HasHeldEquipment(references.Sling), "a member left at an inn is not with the party")

	party.GetAvatar().SetEquippedItem(references.SlotWeapon, references.NoEquipment)
	assert.True(t, party.HasHeldEquipment(references.Dagger), "an item lost straight from a hand stays remembered")

	require.NoError(t, party.JoinNPC(references.NPCReference{}, "Iolo"))
	party.GetCharacter(1).SetEquippedItem(references.SlotWeapon, references.NoEquipment)
	assert.True(t, party.HasHeldEquipment(references.Crossbow))

	inserted := party.PickUpCharacterFromInn(2)
	party.GetCharacter(inserted).SetEquippedItem(references.SlotWeapon, references.NoEquipment)
	assert.True(t, party.HasHeldEquipment(references.Sling))

	require.NoError(t, party.AddCharacterToActiveParty(3))
	party.GetCharacter(3).SetEquippedItem(references.SlotWeapon, references.NoEquipment)
	assert.True(t, party.HasHeldEquipment(references.Bow))

	assert.Equal(t,
		[]references.Equipment{references.Dagger, references.Sling, references.Bow, references.Crossbow},
		party.HeldEquipmentKinds())
}

func TestHeldEquipmentCoversWhatThePartyHoldsNow(t *testing.T) {
	var roster [NRosterSlots]*PlayerCharacter
	roster[0] = heldEquipmentTestCharacter("Avatar", PartyMapActive, references.NoEquipment)
	party := NewPartyStateFromRoster(roster)
	require.Empty(t, party.HeldEquipmentKinds())

	// Neither change passes through a remembering call.
	party.GetAvatar().SetEquippedItem(references.SlotWeapon, references.LongSword)
	(*party.Inventory.Equipment.GetQuantity(references.Sling)).Set(1)

	assert.Equal(t, []references.Equipment{references.Sling, references.LongSword}, party.HeldEquipmentKinds())
}

func heldEquipmentTestCharacter(name string, partyMap PartyMap, weapon references.Equipment) *PlayerCharacter {
	character := &PlayerCharacter{PartyMap: partyMap}
	copy(character.Name[:], name)
	for _, slot := range references.EquipmentSlots() {
		character.SetEquippedItem(slot, references.NoEquipment)
	}
	character.SetEquippedItem(references.SlotWeapon, weapon)

	return character
}
