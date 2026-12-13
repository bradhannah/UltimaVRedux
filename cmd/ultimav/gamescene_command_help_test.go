package main

import (
	"testing"

	"github.com/bradhannah/UltimaVRedux/internal/config"
	"github.com/bradhannah/UltimaVRedux/test/gamefixture"

	"github.com/bradhannah/UltimaVRedux/internal/event_queue"
	"github.com/bradhannah/UltimaVRedux/internal/references"
	"github.com/bradhannah/UltimaVRedux/internal/ui/widgets"
	"github.com/bradhannah/UltimaVRedux/pkg/input"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/stretchr/testify/require"
)

func TestCommandHelpPrimaryRouteAcrossMapContexts(t *testing.T) {
	for _, location := range []references.Location{references.BritanniaUnderworld, references.Deceit} {
		t.Run(location.String(), func(t *testing.T) {
			state, callbacks := gamefixture.NewIntegrationTestBuilder(t).WithLocation(location).WithPlayerAt(1, 1).WithRandomSeed(42).WithSystemCallbacks().Build()
			scene := newSurfaceCompletionTestScene(state)
			initializeDungeonUpdateTestScene(scene, state)
			scene.keyboard = input.NewKeyboardWithKeyStateSource(-1, func(key ebiten.Key) bool { return key == ebiten.KeySlash })
			calls := state.GetRNG().Calls()
			require.NoError(t, scene.Update(nil))
			_, help := scene.dialogStack.PeekTopModalDialog().(*widgets.CommandHelpDialog)
			require.True(t, help)
			require.Equal(t, calls, state.GetRNG().Calls())
			require.Empty(t, callbacks.TimeAdvanced())
		})
	}
	t.Run("combat", func(t *testing.T) {
		state, callbacks := newProductionCombatCastState(t)
		scene := newSurfaceCompletionTestScene(state)
		initializeDungeonUpdateTestScene(scene, state)
		scene.keyboard = input.NewKeyboardWithKeyStateSource(-1, func(key ebiten.Key) bool { return key == ebiten.KeySlash })
		identity, calls := state.CombatScene.GetCurrentTurnIdentity(), state.GetRNG().Calls()
		require.NoError(t, scene.Update(nil))
		_, help := scene.dialogStack.PeekTopModalDialog().(*widgets.CommandHelpDialog)
		require.True(t, help)
		require.Equal(t, identity, state.CombatScene.GetCurrentTurnIdentity())
		require.Equal(t, calls, state.GetRNG().Calls())
		require.Empty(t, callbacks.TimeAdvanced())
	})
}

func TestCommandHelpCannotInterceptWorkflowOwnership(t *testing.T) {
	scene, state, _ := newSmashedInputTestScene(t, 2, smashedInputHitSeed(1))
	state.EventQueueManager.Workflow("test_owned_input").Priority(event_queue.PriorityNormal).Sequential().BlockInput().First(func() {}).Wait(10000).Start()
	t.Cleanup(state.EventQueueManager.Shutdown)
	require.False(t, scene.handleCommandHelpShortcut(ebiten.KeySlash))
	require.Zero(t, scene.dialogStack.Count())
}

func TestCommandHelpPrimaryRoutePrecedesIntoxication(t *testing.T) {
	for _, shifted := range []bool{false, true} {
		scene, state, callbacks := newSmashedInputTestScene(t, 2, smashedInputHitSeed(1))
		scene.spriteSheet = sharedPresentationTestSpriteSheet()
		held := map[ebiten.Key]bool{ebiten.KeySlash: true, ebiten.KeyShift: shifted}
		scene.keyboard = input.NewKeyboardWithKeyStateSource(-1, func(key ebiten.Key) bool { return held[key] })
		before, err := state.CaptureSaveSnapshot()
		require.NoError(t, err)
		require.NoError(t, scene.Update(nil))
		_, help := scene.dialogStack.PeekTopModalDialog().(*widgets.CommandHelpDialog)
		require.True(t, help, "/ and shifted / must route to Help")
		after, err := state.CaptureSaveSnapshot()
		require.NoError(t, err)
		require.Equal(t, before.Random, after.Random)
		require.Equal(t, before.Effects.Smashed, after.Effects.Smashed)
		require.Equal(t, before.Party, after.Party)
		require.Empty(t, callbacks.TimeAdvanced())
	}
}

func TestCommandHelpDoesNotStealSecondaryDirectionInput(t *testing.T) {
	scene, state, callbacks := newSmashedInputTestScene(t, 2, smashedInputHitSeed(1))
	scene.secondaryKeyState = LookDirectionInput
	scene.keyboard = input.NewKeyboardWithKeyStateSource(-1, func(key ebiten.Key) bool { return key == ebiten.KeySlash })
	require.NoError(t, scene.Update(nil))
	require.Zero(t, scene.dialogStack.Count())
	require.Equal(t, LookDirectionInput, scene.secondaryKeyState)
	require.Equal(t, 2, captureSmashed(t, state))
	require.Empty(t, callbacks.TimeAdvanced())
}

func TestCommandHelpDetachedContextDescriptions(t *testing.T) {
	for _, context := range []references.GeneralMapType{references.SmallMapType, references.LargeMapType, references.DungeonMapType, references.CombatMapType} {
		entries := commandHelpEntries(context)
		foundJournal, foundMap, foundDirection := false, false, false
		for _, entry := range entries {
			require.NotEmpty(t, entry.Purpose)
			require.True(t, entry.NextInput != "" || entry.Unavailable != "")
			if entry.Key == commandHelpJournalKeys {
				foundJournal = true
			}
			if entry.Key == commandHelpMapKeys {
				foundMap = true
				require.Equal(t, context == references.CombatMapType, entry.Unavailable != "")
			}
			if entry.Key == "Ctrl+N" {
				require.Contains(t, entry.NextInput, "Needs a sextant reading")
				if context == references.LargeMapType {
					require.Empty(t, entry.Unavailable)
				} else {
					require.NotEmpty(t, entry.Unavailable)
				}
			}
			if entry.Key == commandHelpHelpKeys {
				require.Contains(t, entry.NextInput, "Space turns the page")
			}
			if entry.Key == "C" {
				require.Contains(t, entry.NextInput, "Casting spends MP and one mixture.")
				require.Contains(t, entry.NextInput, "Cancelling costs nothing")
				require.NotContains(t, entry.NextInput, "before choice")
				require.NotContains(t, entry.NextInput, "does not refund")
				require.NotContains(t, entry.NextInput, "Cancelling uses the combat action")
				if context == references.CombatMapType {
					require.Contains(t, entry.NextInput, "preserves the combat action")
				}
			}
			if entry.Key == "T" && context == references.CombatMapType {
				require.NotEmpty(t, entry.Unavailable)
			}
			if entry.Key == "A" && context == references.CombatMapType {
				// The aiming prompt leaves its keys and the panel's letters to Help.
				require.Contains(t, entry.NextInput, "Esc cancels before the first attack")
				require.Contains(t, entry.NextInput, "Space skips at your own square")
				require.Contains(t, entry.NextInput, "R is a weapon's range and D is the distance to the target")
			}
			if context == references.DungeonMapType {
				switch entry.Key {
				case "B", "X", "P":
					require.NotEmpty(t, entry.Unavailable)
				case "L", "S":
					require.Contains(t, entry.NextInput, "Up: Ahead, Down: Here")
					require.Contains(t, entry.NextInput, "Space or Esc: Pass")
				}
			}
			if entry.Key == "Y" && context == references.LargeMapType {
				require.Contains(t, entry.NextInput, "raises or lowers the sails")
			}
			if entry.Key == "0 / 1-6" && context == references.CombatMapType {
				require.Contains(t, entry.NextInput, "act alone while the others pass")
			}
			if entry.Key == "A" && context == references.SmallMapType {
				require.Contains(t, entry.NextInput, "Space passes the turn")
				foundDirection = true
			}
			if context == references.SmallMapType || context == references.LargeMapType {
				switch entry.Key {
				case "A", "G", "J", "L", "O", "P", "S", "T":
					require.Contains(t, entry.NextInput, "costs no turn")
					require.NotContains(t, entry.NextInput, "not Esc")
				case "K":
					require.Contains(t, entry.NextInput, "Esc cancels an uncommitted direction")
				}
			}
		}
		require.True(t, foundJournal)
		require.True(t, foundMap, "Help lists the Traveller's map")
		if context == references.SmallMapType {
			require.True(t, foundDirection)
		}
	}
}

func TestEscapeMenuHelpRetainsMenuOwner(t *testing.T) {
	scene := newEscapeMenuTestScene()
	scene.spriteSheet = sharedPresentationTestSpriteSheet()
	scene.DoEscapeMenu(NewGame(scene))
	menu := requireEscapeMenuDialog[*widgets.ButtonListModal](t, scene)
	for range len(menu.ButtonTexts()) - 1 {
		menu.GoDown()
	}
	pressEscapeMenuWidgetKey(scene, menu, ebiten.KeyEnter)
	help := requireEscapeMenuDialog[*widgets.CommandHelpDialog](t, scene)
	pressEscapeMenuWidgetKey(scene, help, ebiten.KeyEscape)
	require.Same(t, menu, scene.dialogStack.PeekTopModalDialog())
}

// Every Help entry is grouped for the Right now page, and a new player is
// pointed at Help until it has been opened once.
func TestCommandHelpGroupsEveryKeyAndOffersItsHintUntilSeen(t *testing.T) {
	for _, context := range []references.GeneralMapType{references.LargeMapType, references.CombatMapType} {
		for _, entry := range commandHelpEntries(context) {
			require.NotEmpty(t, entry.Group, entry.Key)
		}
	}
	state, _ := newProductionCombatCastState(t)
	scene := newProductionCastTestScene(state)
	scene.offerHelpHint()
	require.NotContains(t, scene.output.GetOutputStr(false), "Help", "a scene without settings is never offered the hint")
	scene.gameConfig = &config.UltimaVConfiguration{GameplayConfiguration: config.DefaultGameplayConfiguration()}
	scene.offerHelpHint()
	require.Contains(t, scene.output.GetOutputStr(false), "[F1] Help")
	scene.gameConfig.GameplayConfiguration.HelpHintSeen = true
	before := scene.output.GetOutputStr(false)
	scene.offerHelpHint()
	require.Equal(t, before, scene.output.GetOutputStr(false))
}
