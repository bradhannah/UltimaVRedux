package game_state

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bradhannah/UltimaVRedux/internal/party_state"
	"github.com/bradhannah/UltimaVRedux/internal/references"
	"github.com/bradhannah/UltimaVRedux/internal/save_snapshot"
)

func TestEquipmentThePartyHasHeldSurvivesASaveAndAnOlderSaveStartsFromItsHoldings(t *testing.T) {
	empty := byte(references.NoEquipment)
	var roster [party_state.NRosterSlots]*party_state.PlayerCharacter
	roster[0] = &party_state.PlayerCharacter{
		Helmet: empty, Armor: empty, Weapon: byte(references.Dagger), Shield: empty, Ring: empty, Amulet: empty,
	}
	state := &GameState{PartyState: *party_state.NewPartyStateFromRoster(roster)}
	inventory := &state.PartyState.Inventory
	inventory.Equipment.Set(references.MagicAxe, 1)
	inventory.Equipment.Set(references.MagicAxe, 0)
	inventory.Equipment.Set(references.Sling, 2)
	require.False(t, state.PartyState.HasHeldEquipment(references.JeweledSword))

	var snapshot save_snapshot.SaveSnapshot
	state.captureParty(&snapshot)
	state.captureInventory(&snapshot)
	assert.Equal(t,
		[]int{references.Dagger.ID(), references.Sling.ID(), references.MagicAxe.ID()},
		snapshot.EquipmentHeld, "the saved record is ascending and covers stock, readied and past kinds")

	restored := &GameState{}
	require.NoError(t, restored.restoreParty(snapshot))
	assert.True(t, restored.PartyState.HasHeldEquipment(references.MagicAxe),
		"a kind the party no longer has stays remembered")
	assert.Equal(t, state.PartyState.HeldEquipmentKinds(), restored.PartyState.HeldEquipmentKinds())

	snapshot.EquipmentHeld = nil // A save made before the record existed.
	older := &GameState{}
	require.NoError(t, older.restoreParty(snapshot))
	assert.False(t, older.PartyState.HasHeldEquipment(references.MagicAxe), "an older save cannot know what was lost")
	assert.True(t, older.PartyState.HasHeldEquipment(references.Sling), "an older save starts from the party's stock")
	assert.True(t, older.PartyState.HasHeldEquipment(references.Dagger),
		"an older save starts from what members have readied")
}
