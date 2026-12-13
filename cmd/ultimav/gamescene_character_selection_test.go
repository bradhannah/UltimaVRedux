package main

import (
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bradhannah/UltimaVRedux/internal/config"
	"github.com/bradhannah/UltimaVRedux/internal/display"
	"github.com/bradhannah/UltimaVRedux/internal/game_state"
	"github.com/bradhannah/UltimaVRedux/internal/map_units"
	"github.com/bradhannah/UltimaVRedux/internal/party_state"
	"github.com/bradhannah/UltimaVRedux/internal/references"
	"github.com/bradhannah/UltimaVRedux/internal/sprites"
	"github.com/bradhannah/UltimaVRedux/internal/ui/widgets"
	"github.com/bradhannah/UltimaVRedux/pkg/input"
	"github.com/bradhannah/UltimaVRedux/test/gamefixture"
	beradrng "github.com/bradhannah/berad-sdk/modules/berad-rng"
)

func TestCharacterSelectionCasterProfileExplainsEveryActor(t *testing.T) {
	scene := newCharacterSelectionProfileScene(t)
	avatar := scene.gameState.PartyState.GetCharacter(0)
	avatar.Class = party_state.Wizard
	avatar.SetMp(8)
	iolo := scene.gameState.PartyState.GetCharacter(1)
	iolo.Class = party_state.Fighter
	shamino := scene.gameState.PartyState.GetCharacter(2)
	shamino.Class = party_state.Wizard
	shamino.SetStatus(party_state.Sleep)

	options := scene.characterSelectionOptions(characterSelectionContext{Profile: characterSelectionCaster})

	require.Len(t, options, 3)
	assert.Equal(t, widgets.CharacterSelectionAvailable, selectionOption(t, options, 0).State)
	assert.Equal(t, widgets.CharacterSelectionUnavailable, selectionOption(t, options, 1).State)
	assert.Contains(t, selectionOption(t, options, 1).Details[0], "No magical ability!")
	assert.Equal(t, widgets.CharacterSelectionUnavailable, selectionOption(t, options, 2).State)
	assert.Equal(t, "Asleep", selectionOption(t, options, 2).Status)
}

func TestHealingChoicesExposeCurrentHealthWithoutChangingEligibility(t *testing.T) {
	scene := newCharacterSelectionProfileScene(t)
	character := scene.gameState.PartyState.GetAvatar()
	character.SetHp(character.GetMaxHp())
	character.SubtractHp(17)
	options := scene.characterSelectionOptions(characterSelectionContext{Profile: characterSelectionSpellTarget, Spell: references.Mani})
	health := selectionOption(t, options, 0).Health
	require.NotNil(t, health)
	require.EqualValues(t, 17, health.Missing)
	require.Equal(t, character.GetCurrentHp(), health.Current)
	character.AddHp(17)
	require.EqualValues(t, 17, health.Missing, "display snapshot must remain detached")
	caster := scene.characterSelectionOptions(characterSelectionContext{Profile: characterSelectionCaster})
	require.Nil(t, selectionOption(t, caster, 0).Health)
}

func TestHealingChoiceSaysAlreadyFullOnlyForAMemberAtFullHealth(t *testing.T) {
	scene := newCharacterSelectionProfileScene(t)
	hurt := scene.gameState.PartyState.GetCharacter(0)
	hurt.SetHp(hurt.GetMaxHp())
	hurt.SubtractHp(5)
	full := scene.gameState.PartyState.GetCharacter(1)
	full.SetHp(full.GetMaxHp())
	for _, spell := range []references.Spell{references.Mani, references.VasMani} {
		options := scene.characterSelectionOptions(characterSelectionContext{Profile: characterSelectionSpellTarget, Spell: spell})
		assert.NotContains(t, selectionOption(t, options, 0).Details, "Already at full health.")
		assert.Contains(t, selectionOption(t, options, 1).Details, "Already at full health.")
		assert.Empty(t, selectionOption(t, options, 1).Facts, "the health columns already show HP")
	}
}

func TestSelectionPaneGivesHPOnlyWhereTheRowDoesNot(t *testing.T) {
	scene := newCharacterSelectionProfileScene(t)
	for _, test := range []struct {
		name    string
		context characterSelectionContext
		wantHP  bool
	}{
		{"cure poison", characterSelectionContext{Profile: characterSelectionSpellTarget, Spell: references.AnNox}, true},
		{"heal", characterSelectionContext{Profile: characterSelectionSpellTarget, Spell: references.Mani}, false},
		{"yellow potion", characterSelectionContext{Profile: characterSelectionPotionTarget, Potion: references.Yellow}, false},
		{"red potion", characterSelectionContext{Profile: characterSelectionPotionTarget, Potion: references.Red}, true},
		{"resurrection scroll", characterSelectionContext{Profile: characterSelectionResurrectionScroll}, false},
	} {
		option := selectionOption(t, scene.characterSelectionOptions(test.context), 0)
		assert.Equal(t, test.wantHP, len(option.Facts) == 1 && option.Facts[0].Label == "HP", test.name)
		assert.Equal(t, !test.wantHP, option.Health != nil, test.name)
	}
}

func TestCharacterSelectionSpellProfilesKeepIneffectiveTargetsConfirmable(t *testing.T) {
	scene := newCharacterSelectionProfileScene(t)
	scene.gameState.PartyState.GetCharacter(0).SetStatus(party_state.Poisoned)
	scene.gameState.PartyState.GetCharacter(1).SetStatus(party_state.Good)
	scene.gameState.PartyState.GetCharacter(2).SetStatus(party_state.Dead)

	options := scene.characterSelectionOptions(characterSelectionContext{
		Profile: characterSelectionSpellTarget,
		Spell:   references.AnNox,
	})

	assert.Equal(t, widgets.CharacterSelectionAvailable, selectionOption(t, options, 0).State)
	assert.Equal(t, widgets.CharacterSelectionWarning, selectionOption(t, options, 1).State)
	assert.Equal(t, widgets.CharacterSelectionWarning, selectionOption(t, options, 2).State)
	assert.Contains(t, selectionOption(t, options, 1).Details[1], "spent even with no effect")
	assert.Equal(t, []string{"An Nox cures poison."}, selectionOption(t, options, 0).Details,
		"a member the spell works on is told what it does, once")
}

// A spell, a potion and a scroll ask who receives them in the same words.
func TestRecipientPickersAskTheSameQuestion(t *testing.T) {
	assert.Equal(t, "Mani: who is it for?", recipientPickerTitle(references.GetSpellName(references.Mani)))
	assert.Equal(t, "Red Potion: who is it for?",
		recipientPickerTitle(characterSelectionPotionName(references.Red)+" Potion"))
}

// A title must not be cut and a fact must stay on its line at every window
// size. At 1920x1080 the crystal ball's "Intelligence: 14" was one letter too
// long, so the number dropped to the next line. The longest name beside the
// longest condition is cut unless the window grows to hold the row.
func TestPickersShowTitlesAndFactsWholeAtEverySupportedSize(t *testing.T) {
	scene := newCharacterSelectionProfileScene(t)
	scene.keyboard = input.NewKeyboardWithKeyStateSource(0, noSceneTestKeyHeld)
	scene.spriteSheet = &sprites.SpriteSheet{SpriteImage: ebiten.NewImage(512, 256)}
	for index := 0; index < 3; index++ {
		character := scene.gameState.PartyState.GetCharacter(index)
		character.Intelligence = 14
		character.Name = [9]byte{'G', 'e', 'o', 'f', 'f', 'r', 'e', 'y'}
		character.SetStatus(party_state.Poisoned)
	}
	recipients := func(title string, context characterSelectionContext) *widgets.CharacterSelectionDialog {
		return widgets.NewCharacterSelectionDialog(widgets.CharacterSelectionConfig{
			Title: recipientPickerTitle(title), Options: scene.characterSelectionOptions(context),
			OnSelect: func(int) {}, OnCancel: func() {},
			Keyboard: scene.keyboard, SpriteSheet: scene.spriteSheet, Placement: gameScreenPercents,
		})
	}
	pickers := map[string]func() *widgets.CharacterSelectionDialog{
		"crystal ball": func() *widgets.CharacterSelectionDialog {
			return scene.newCrystalBallViewerDialog(func(int) {}, func() {})
		},
		// Yellow is as long as a potion's name gets.
		"potion": func() *widgets.CharacterSelectionDialog {
			return recipients(characterSelectionPotionName(references.Yellow)+" Potion",
				characterSelectionContext{Profile: characterSelectionPotionTarget, Potion: references.Yellow})
		},
		"resurrection scroll": func() *widgets.CharacterSelectionDialog {
			return recipients("In Mani Corp", characterSelectionContext{Profile: characterSelectionResurrectionScroll})
		},
	}
	manager := display.GetManager()
	width, height := manager.GetCurrentSize()
	t.Cleanup(func() { manager.PublishLogicalSize(width, height) })

	for _, size := range config.SupportedWindowResolutions() {
		manager.PublishLogicalSize(size.X, size.Y)
		for name, picker := range pickers {
			assert.Empty(t, picker().LayoutProblemsAt(size.X, size.Y), "%s at %dx%d", name, size.X, size.Y)
		}
	}
}

func TestCharacterSelectionStatusProjectionPreservesSpellEligibility(t *testing.T) {
	scene := newCharacterSelectionProfileScene(t)
	character := scene.gameState.PartyState.GetCharacter(1)
	for _, status := range []party_state.CharacterStatus{
		party_state.Good, party_state.Poisoned, party_state.Sleep, party_state.Charmed, party_state.Dead,
	} {
		for _, spell := range []references.Spell{references.AnNox, references.AnZu} {
			character.SetStatus(status)
			options := scene.characterSelectionOptions(characterSelectionContext{
				Profile: characterSelectionSpellTarget, Spell: spell,
			})
			option := selectionOption(t, options, 1)
			assert.Equal(t, status, option.StatusKind)
			assert.Equal(t, characterSelectionStatus(status), option.Status)
			wantState := widgets.CharacterSelectionWarning
			if (spell == references.AnNox && status == party_state.Poisoned) ||
				(spell == references.AnZu && status == party_state.Sleep) {
				wantState = widgets.CharacterSelectionAvailable
			}
			assert.Equal(t, wantState, option.State)
			character.SetStatus(party_state.Good)
			assert.Equal(t, status, option.StatusKind, "presentation is detached from subsequent status changes")
		}
	}
	assert.Empty(t, characterSelectionNoOneOption().Status)
}

func TestCharacterSelectionPotionProfileAllowsSleepingBlueTargetAndDefersConsumption(t *testing.T) {
	scene := newCharacterSelectionProfileScene(t)
	scene.gameState.PartyState.GetCharacter(0).SetStatus(party_state.Good)
	scene.gameState.PartyState.GetCharacter(1).SetStatus(party_state.Sleep)
	scene.gameState.PartyState.GetCharacter(2).SetStatus(party_state.Dead)

	options := scene.characterSelectionOptions(characterSelectionContext{
		Profile: characterSelectionPotionTarget,
		Potion:  references.Blue,
	})

	assert.Equal(t, widgets.CharacterSelectionWarning, selectionOption(t, options, 0).State)
	assert.Equal(t, widgets.CharacterSelectionAvailable, selectionOption(t, options, 1).State)
	assert.Equal(t, widgets.CharacterSelectionWarning, selectionOption(t, options, 2).State)
	assert.Empty(t, selectionOption(t, options, 1).Details, "a potion that works needs no sentence")
	assert.Equal(t, []string{
		"No noticeable effect on " + scene.gameState.PartyState.GetCharacter(0).GetNameAsString() + " now!",
		"The potion is spent either way.",
	}, selectionOption(t, options, 0).Details, "that it is spent is said where it would be wasted")
}

func TestCharacterSelectionPotionProfileWarnsAboutCombatOnlyFieldEffects(t *testing.T) {
	scene := newCharacterSelectionProfileScene(t)

	for _, potion := range []references.Potion{references.Purple, references.Black} {
		options := scene.characterSelectionOptions(characterSelectionContext{
			Profile: characterSelectionPotionTarget,
			Potion:  potion,
		})

		assert.Equal(t, widgets.CharacterSelectionWarning, selectionOption(t, options, 0).State)
		assert.Contains(t, selectionOption(t, options, 0).Details[0], "No noticeable effect on")
	}
}

func TestCharacterSelectionGuardAndCrystalBallProfilesExposeConsequences(t *testing.T) {
	scene := newCharacterSelectionProfileScene(t)
	scene.gameState.PartyState.GetCharacter(0).SetStatus(party_state.Poisoned)
	scene.gameState.PartyState.GetCharacter(1).SetStatus(party_state.Sleep)
	viewer := scene.gameState.PartyState.GetCharacter(2)
	viewer.SetHp(1)

	guard := scene.characterSelectionOptions(characterSelectionContext{Profile: characterSelectionGuard})
	assert.Equal(t, widgets.CharacterSelectionWarning, selectionOption(t, guard, 0).State)
	assert.Equal(t, []string{
		"A poisoned member cannot keep watch.", "Choosing them camps without a watch.",
	}, selectionOption(t, guard, 0).Details)
	assert.Equal(t, widgets.CharacterSelectionUnavailable, selectionOption(t, guard, 1).State)

	crystal := scene.characterSelectionOptions(characterSelectionContext{Profile: characterSelectionCrystalBall})
	assert.Equal(t, widgets.CharacterSelectionWarning, selectionOption(t, crystal, 2).State)
	assert.Contains(t, selectionOption(t, crystal, 2).Details[1], "lethal")
	assert.Equal(t, "Intelligence", selectionOption(t, crystal, 2).Facts[0].Label)
}

func TestCharacterSelectionOpenJimmyAndSearchProfilesShowOnlyGoverningFacts(t *testing.T) {
	scene := newCharacterSelectionProfileScene(t)
	character := scene.gameState.PartyState.GetCharacter(0)
	character.Dexterity = 23

	open := selectionOption(t, scene.characterSelectionOptions(characterSelectionContext{Profile: characterSelectionOpen}), 0)
	jimmy := selectionOption(t, scene.characterSelectionOptions(characterSelectionContext{Profile: characterSelectionJimmy}), 0)
	search := selectionOption(t, scene.characterSelectionOptions(characterSelectionContext{Profile: characterSelectionSearch}), 0)

	require.Len(t, open.Facts, 1)
	assert.Equal(t, "HP", open.Facts[0].Label)
	assert.Equal(t, "Dexterity", jimmy.Facts[0].Label)
	assert.Equal(t, "23", jimmy.Facts[0].Value)
	assert.Equal(t, "Intelligence", search.Facts[0].Label)
	assert.NotContains(t, open.Details[0], "Dexterity")
}

func TestSurfaceSearchUsesEligibleActiveActorWithoutSelection(t *testing.T) {
	scene, callbacks, direction, seed := newSurfaceSearchActorScene(t)
	activateSurfaceSearchActor(scene, 0, 0)
	activateSurfaceSearchActor(scene, 1, 255)
	require.True(t, scene.gameState.SetActivePlayer(1))
	scene.gameState.SetRandomSeed(seed)

	state := scene.surfaceSearchSecondaryWithDialog(direction, func(surfaceCommandState) {})

	assert.Equal(t, surfaceCommandCompleted, state)
	assert.Nil(t, scene.dialogStack.PeekTopModalDialog())
	assert.Equal(t, []string{"Thou dost find a complex trap!"}, callbacks.Messages)
	assert.Equal(t, []int{1}, callbacks.TimeAdvanced())
}

func TestSurfaceSearchWithoutActiveActorUsesSelectedDialogActor(t *testing.T) {
	scene, callbacks, direction, seed := newSurfaceSearchActorScene(t)
	activateSurfaceSearchActor(scene, 0, 0)
	activateSurfaceSearchActor(scene, 1, 255)
	scene.gameState.ClearActivePlayer()
	scene.gameState.SetRandomSeed(seed)
	completionCalls := 0
	completedState := surfaceCommandCancelled

	state := scene.surfaceSearchSecondaryWithDialog(direction, func(state surfaceCommandState) {
		completionCalls++
		completedState = state
		scene.completeSurfaceCommand(newSurfaceCommandResult(state, references.SmallMapType))
	})

	assert.Equal(t, surfaceCommandDeferred, state)
	assert.Empty(t, callbacks.Messages)
	dialog, ok := scene.dialogStack.PeekTopModalDialog().(*widgets.CharacterSelectionDialog)
	require.True(t, ok)
	assert.Equal(t, "Search: Choose Character", dialog.GetTitle())
	dialog.HandleKeyDown()
	assert.Equal(t, 1, dialog.GetCurrentSelection())
	dialog.HandleEnter()

	assert.Equal(t, 1, completionCalls)
	assert.Equal(t, surfaceCommandCompleted, completedState)
	assert.Equal(t, []string{"Thou dost find a complex trap!"}, callbacks.Messages)
	assert.Equal(t, []int{1}, callbacks.TimeAdvanced())
	assert.Zero(t, scene.dialogStack.Count())
}

func TestSurfaceSearchClearsNewlyIneligibleActorAndUsesFallbackSelection(t *testing.T) {
	scene, callbacks, direction, seed := newSurfaceSearchActorScene(t)
	activateSurfaceSearchActor(scene, 0, 255)
	activateSurfaceSearchActor(scene, 1, 0)
	activateSurfaceSearchActor(scene, 2, 0)
	require.True(t, scene.gameState.SetActivePlayer(1))
	scene.gameState.PartyState.GetCharacter(1).SetStatus(party_state.Sleep)
	scene.gameState.SetRandomSeed(seed)
	completedState := surfaceCommandCancelled

	state := scene.surfaceSearchSecondaryWithDialog(direction, func(state surfaceCommandState) {
		completedState = state
		scene.completeSurfaceCommand(newSurfaceCommandResult(state, references.SmallMapType))
	})

	assert.Equal(t, surfaceCommandDeferred, state)
	assert.Equal(t, -1, scene.gameState.GetActivePlayerIndex())
	assert.Empty(t, callbacks.Messages)
	dialog, ok := scene.dialogStack.PeekTopModalDialog().(*widgets.CharacterSelectionDialog)
	require.True(t, ok)
	assert.Equal(t, widgets.CharacterSelectionUnavailable, selectionOption(t, dialog.GetOptions(), 1).State)
	assert.Equal(t, 0, dialog.GetCurrentSelection())
	dialog.HandleEnter()

	assert.Equal(t, surfaceCommandCompleted, completedState)
	assert.Equal(t, []string{"Thou dost find a complex trap!"}, callbacks.Messages)
	assert.Equal(t, []int{1}, callbacks.TimeAdvanced())
	assert.Zero(t, scene.dialogStack.Count())
}

func TestSurfaceSearchClearsCharmedActiveActorAndUsesFallbackSelection(t *testing.T) {
	scene, _, direction, seed := newSurfaceSearchActorScene(t)
	activateSurfaceSearchActor(scene, 0, 255)
	activateSurfaceSearchActor(scene, 1, 0)
	activateSurfaceSearchActor(scene, 2, 0)
	require.True(t, scene.gameState.SetActivePlayer(1))
	scene.gameState.PartyState.GetCharacter(1).SetStatus(party_state.Charmed)
	scene.gameState.SetRandomSeed(seed)

	state := scene.surfaceSearchSecondaryWithDialog(direction, func(surfaceCommandState) {})

	assert.Equal(t, surfaceCommandDeferred, state)
	assert.Equal(t, -1, scene.gameState.GetActivePlayerIndex())
	dialog, ok := scene.dialogStack.PeekTopModalDialog().(*widgets.CharacterSelectionDialog)
	require.True(t, ok)
	assert.Equal(t, widgets.CharacterSelectionUnavailable, selectionOption(t, dialog.GetOptions(), 1).State)
}

func newSurfaceSearchActorScene(
	t *testing.T,
) (*GameScene, *game_state.MockSystemCallbacks, references.Direction, uint64) {
	t.Helper()
	seed := surfaceSearchLowIntelligenceSeed(t)
	state, callbacks := gamefixture.NewIntegrationTestBuilder(t).
		WithLocation(references.LordBritishsCastle).
		WithFloor(references.MainFloor).
		WithRandomSeed(seed).
		WithSystemCallbacks().
		Build()
	for index := range party_state.NRosterSlots {
		character := state.PartyState.GetCharacter(index)
		if character != nil {
			character.PartyMap = party_state.PartyMapUnrecruited
		}
	}
	for _, unit := range *state.CurrentNPCAIController.GetNpcs() {
		chest, ok := unit.(*map_units.NPCFriendly)
		if !ok || !chest.IsSurfaceChest() {
			continue
		}
		chest.RestoreSurfaceChestNumber(0x80 | 30)
		state.MapState.PlayerLocation.Floor = chest.Floor()
		if chest.Pos().X > 0 {
			state.MapState.PlayerLocation.Position = references.Position{X: chest.Pos().X - 1, Y: chest.Pos().Y}
			callbacks.Reset()

			return newSurfaceCompletionTestScene(state), callbacks, references.Right, seed
		}
		state.MapState.PlayerLocation.Position = references.Position{X: chest.Pos().X + 1, Y: chest.Pos().Y}
		callbacks.Reset()

		return newSurfaceCompletionTestScene(state), callbacks, references.Left, seed
	}
	t.Fatal("Lord British's Castle fixture has no searchable surface chest")

	return nil, nil, references.NoneDirection, 0
}

func activateSurfaceSearchActor(scene *GameScene, index int, intelligence byte) {
	character := scene.gameState.PartyState.GetCharacter(index)
	character.PartyMap = party_state.PartyMapActive
	character.SetStatus(party_state.Good)
	character.Intelligence = intelligence
}

func surfaceSearchLowIntelligenceSeed(t *testing.T) uint64 {
	t.Helper()
	for seed := uint64(1); seed < 1000; seed++ {
		if beradrng.New(seed).Intn(32)+1 < 31 {
			return seed
		}
	}
	t.Fatal("no deterministic low-intelligence Search seed found")

	return 0
}

func newCharacterSelectionProfileScene(t *testing.T) *GameScene {
	t.Helper()
	state, _ := gamefixture.NewIntegrationTestBuilder(t).
		WithLocation(references.Britain).
		WithSystemCallbacks().
		Build()
	for index := 0; index < 3; index++ {
		state.PartyState.GetCharacter(index).PartyMap = party_state.PartyMapActive
		state.PartyState.GetCharacter(index).SetStatus(party_state.Good)
	}
	for index := 3; index < party_state.MaxActiveParty; index++ {
		state.PartyState.GetCharacter(index).PartyMap = party_state.PartyMapUnrecruited
	}

	return &GameScene{gameState: state}
}

func selectionOption(
	t *testing.T,
	options []widgets.CharacterSelectionOption,
	characterIndex int,
) widgets.CharacterSelectionOption {
	t.Helper()
	for _, option := range options {
		if option.CharacterIndex == characterIndex {
			return option
		}
	}
	t.Fatalf("character %d not found", characterIndex)

	return widgets.CharacterSelectionOption{}
}
