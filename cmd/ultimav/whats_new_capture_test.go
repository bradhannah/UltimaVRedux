package main

import (
	"encoding/json"
	"fmt"
	"image"
	stdcolor "image/color"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/stretchr/testify/require"

	"github.com/bradhannah/UltimaVRedux/internal/config"
	"github.com/bradhannah/UltimaVRedux/internal/display"
	"github.com/bradhannah/UltimaVRedux/internal/journal"
	"github.com/bradhannah/UltimaVRedux/internal/player_save"
	"github.com/bradhannah/UltimaVRedux/internal/references"
	"github.com/bradhannah/UltimaVRedux/internal/save_snapshot"
	"github.com/bradhannah/UltimaVRedux/internal/sprites"
	"github.com/bradhannah/UltimaVRedux/internal/text"
	"github.com/bradhannah/UltimaVRedux/internal/ui/widgets"
	"github.com/bradhannah/UltimaVRedux/test/originaldata"
)

// whatsNewCaptureDirEnv names an existing folder outside the repository. With
// it set, TestCaptureWhatsNewPictures stages each What's New subject in the real
// game and writes the strips that internal/sprites/assets/whatsnew holds.
// Review the new strips, then copy them over the stored ones. Without it the
// test only checks that every card has a recipe.
const whatsNewCaptureDirEnv = "ULTIMA5_WHATS_NEW_CAPTURE_DIR"

// whatsNewCapture is one staged subject. top is the first row of its strip on a
// 720-row screen; taller screens scale it. topWide, when set, is that row on the
// wider screen instead, for a list the scaled strip would cut through a line of.
type whatsNewCapture struct {
	name    string
	top     int
	topWide int
	stage   func(t *testing.T, scene *GameScene) *ebiten.Image
}

func TestCaptureWhatsNewPictures(t *testing.T) {
	captures := whatsNewCaptures()
	cards := text.WhatsNewCards()
	require.Len(t, captures, len(cards))
	for index, card := range cards {
		require.Equal(t, card.Picture, captures[index].name, "every card has a recipe for its picture")
	}
	directory := os.Getenv(whatsNewCaptureDirEnv)
	if directory == "" {
		return // The check above remains mandatory; only the retake is opt-in.
	}
	require.True(t, filepath.IsAbs(directory), "the capture folder must be an absolute path")
	const referenceWidth, referenceHeight, stripHeight = 1280, 720, 348
	for _, width := range sprites.WhatsNewPictureWidths() {
		height := width * referenceHeight / referenceWidth
		for _, capture := range captures {
			t.Run(fmt.Sprintf("%s-%d", capture.name, width), func(t *testing.T) {
				scene := whatsNewCaptureScene(t, width, height)
				frame := capture.stage(t, scene)
				top := capture.top * width / referenceWidth
				if width != referenceWidth && capture.topWide != 0 {
					top = capture.topWide
				}
				strip := image.Rect(0, top, width, top+stripHeight*width/referenceWidth)
				writeWhatsNewStrip(t, frame, strip, filepath.Join(directory, capture.name+"-"+strconv.Itoa(width)+".png"))
			})
		}
	}
}

func whatsNewCaptures() []whatsNewCapture {
	const configureTop, configureTopWide = 98, 134
	configure := func(name string, row int) whatsNewCapture {
		return whatsNewCapture{
			name: name, top: configureTop, topWide: configureTopWide,
			stage: func(t *testing.T, scene *GameScene) *ebiten.Image { return stageWhatsNewConfigure(t, scene, row) },
		}
	}

	return []whatsNewCapture{
		{name: "journal", top: 52, topWide: 0, stage: stageWhatsNewJournal},
		{name: "map", top: 0, topWide: 0, stage: stageWhatsNewMap},
		{name: "spells", top: 52, topWide: 67, stage: stageWhatsNewSpells},
		{name: "battle", top: 146, topWide: 0, stage: stageWhatsNewBattle},
		{name: "light", top: 260, topWide: 0, stage: stageWhatsNewLight},
		configure("experience", gameplayDeedExperienceIndex),
		{name: "small", top: 270, topWide: 0, stage: stageWhatsNewDoor},
		configure("rules", gameplayFlexibleSextantUseIndex),
		{name: "saves", top: 12, topWide: 0, stage: stageWhatsNewSaves},
		{name: "rest", top: 122, topWide: 0, stage: drawWhatsNewScene},
	}
}

// whatsNewCaptureScene builds the whole game scene from the original's opening
// save, with default settings and the hero renamed so no player's name shows.
func whatsNewCaptureScene(t *testing.T, width, height int) *GameScene {
	t.Helper()
	gameDataPath := originaldata.Directory(t, "DATA.OVL", "SAVED.GAM")
	gameConfig, err := config.NewUltimaVConfigurationWithPath(gameDataPath)
	require.NoError(t, err)
	gameConfig.SoundDisabled = true
	gameConfig.DisplayConfiguration.EnableFpsLimiting = false
	manager := display.GetManager()
	saved := *manager
	t.Cleanup(func() { *manager = saved })
	manager.PublishLogicalSize(width, height)
	scene, err := newGameSceneFromOriginalSave(gameConfig, filepath.Join(gameDataPath, "SAVED.GAM"))
	require.NoError(t, err)
	t.Cleanup(scene.Dispose)
	avatar := scene.gameState.PartyState.GetAvatar()
	clear(avatar.Name[:])
	copy(avatar.Name[:], "Avatar")

	return scene
}

func drawWhatsNewScene(_ *testing.T, scene *GameScene) *ebiten.Image {
	width, height := display.GetManager().GetCurrentSize()
	screen := ebiten.NewImage(width, height)
	scene.Draw(screen)

	return screen
}

func pressWhatsNewDialogKey(scene *GameScene, key ebiten.Key) {
	scene.keyboard.SimulateKeyPress(key)
	scene.dialogStack.PeekTopModalDialog().Update()
}

// pumpWhatsNewScene lets real time pass so pauses, turns and pop-ups play out.
func pumpWhatsNewScene(t *testing.T, scene *GameScene, game *Game, frames int) {
	t.Helper()
	for range frames {
		require.NoError(t, scene.Update(game))
		time.Sleep(8 * time.Millisecond)
	}
}

func stageWhatsNewJournal(t *testing.T, scene *GameScene) *ebiten.Image {
	state := scene.gameState
	_, clues, err := state.AddPlayerNoteSection("Clues")
	require.NoError(t, err)
	for _, note := range []struct {
		section     uint64
		title, text string
	}{
		{journal.NoteSectionToDo, "Find a healer", "Shamino is badly hurt."},
		{journal.NoteSectionToDo, "Keys and torches", "Buy both before going underground."},
		{journal.NoteSectionPlaces, "Hut in the woods", "Someone lives here. Come back by day."},
		{clues, "The innkeeper's hint", "Ask again once the others have gone to bed."},
	} {
		_, _, err = state.AddPlayerNote(note.section, note.title, note.text, "", nil)
		require.NoError(t, err)
	}
	scene.ShowQuestJournalDossier(state.CurrentQuestJournalDossier())
	for range 12 {
		if scene.journalSession.dialog.GetActiveTab() == widgets.QuestJournalNotesTab {
			break
		}
		pressWhatsNewDialogKey(scene, ebiten.KeyTab)
	}
	require.Equal(t, widgets.QuestJournalNotesTab, scene.journalSession.dialog.GetActiveTab())
	pressWhatsNewDialogKey(scene, ebiten.KeyDown)

	return drawWhatsNewScene(t, scene)
}

func stageWhatsNewMap(t *testing.T, scene *GameScene) *ebiten.Image {
	state := scene.gameState
	state.PartyState.Inventory.QuestItems.Set(references.Sextant, 1)
	state.DateTime.Hour = 22
	// North of the start, so the note's callout sits inside the strip.
	_, err := state.DebugSetWorldPosition(
		state.MapState.PlayerLocation.Location, 0, references.Position{X: 84, Y: 72})
	require.NoError(t, err)
	draft, err := state.BeginAtlasNoteDraft(0)
	require.NoError(t, err)
	_, err = state.CommitAtlasNote(draft, "Good camp", "Sheltered. Water close by.")
	require.NoError(t, err)
	game := &Game{}
	game.atlasTexture.root = t.TempDir() // Keep the Map's cache out of the user's folders.
	scene.openAtlas(game)

	return drawWhatsNewScene(t, scene)
}

func stageWhatsNewSpells(t *testing.T, scene *GameScene) *ebiten.Image {
	state := scene.gameState
	for spell, count := range map[references.Spell]uint16{references.InLor: 4, references.Mani: 3, references.AnNox: 2} {
		_, err := state.SetDebugSpellQuantity(spell, count)
		require.NoError(t, err)
	}
	for reagent, count := range []uint16{12, 9, 7, 6, 0, 2, 0, 0} {
		state.PartyState.Inventory.Reagent.Set(references.Reagent(reagent), count)
	}
	scene.dialogStack.PushModalDialog(widgets.NewReagentMixingDialog(
		scene.keyboard, state.CurrentSpellCatalog(), scene.buildReagentInventory()))

	return drawWhatsNewScene(t, scene)
}

func stageWhatsNewBattle(t *testing.T, scene *GameScene) *ebiten.Image {
	scene.Activate()
	state := scene.gameState
	for index := range state.PartyState.GetCharacterCount() {
		member := state.PartyState.GetCharacter(index)
		member.AddHp(member.GetMaxHp())
	}
	request := validEncounterDebugRequest()
	request.Arguments["britanniaMap"] = json.RawMessage(`7`)
	request.Arguments["monsterType"] = json.RawMessage(`"` + strconv.Itoa(int(references.MonsterTroll)) + `"`)
	request.Arguments["friends"] = json.RawMessage(`false`)
	result := executeSecondBatchStateDebugCommand(request, state)
	require.True(t, result.Success, result.ErrorCode)
	game := &Game{}
	const turns, framesPerTurn, spaceEvery = 11, 170, 3
	for turn := 1; turn <= turns; turn++ {
		key := ebiten.KeyTab
		if turn%spaceEvery == 0 {
			key = ebiten.KeySpace
		}
		scene.combatMapInputHandler(key)
		pumpWhatsNewScene(t, scene, game, framesPerTurn)
	}

	return drawWhatsNewScene(t, scene)
}

func stageWhatsNewConfigure(t *testing.T, scene *GameScene, row int) *ebiten.Image {
	placement := &sprites.PercentBasedPlacement{StartPercentX: 0, EndPercentX: 1, StartPercentY: 0, EndPercentY: 1}
	dialog := NewConfigurationDialog(placement, scene.keyboard, func() {}, scene.gameConfig, nil)
	for dialog.focusedGameplayIndex < row {
		pressAudioSettingsKey(dialog, ebiten.KeyDown)
	}
	require.Equal(t, row, dialog.focusedGameplayIndex)
	width, height := display.GetManager().GetCurrentSize()
	screen := ebiten.NewImage(width, height)
	dialog.Draw(screen)

	return screen
}

// stageWhatsNewDoor walks into the first of Britain's doors that opens.
func stageWhatsNewDoor(t *testing.T, scene *GameScene) *ebiten.Image {
	scene.Activate()
	state := scene.gameState
	// A shop door with floor on its south side.
	door := references.Position{X: 22, Y: 4}
	_, err := state.DebugSetWorldPosition(references.Britain, 0, references.Position{X: door.X, Y: door.Y + 1})
	require.NoError(t, err)
	scene.output.Clear()
	scene.handleMovement("North", ebiten.KeyUp)
	game := &Game{}
	const framesToOpen = 90
	pumpWhatsNewScene(t, scene, game, framesToOpen)

	return drawWhatsNewScene(t, scene)
}

// stageWhatsNewLight lights a torch after dark in Britain, between the wall
// torches of its gate and the lamps of its avenue.
func stageWhatsNewLight(t *testing.T, scene *GameScene) *ebiten.Image {
	scene.Activate()
	state := scene.gameState
	state.DateTime.Hour = 22
	_, err := state.DebugSetWorldPosition(references.Britain, 0, references.Position{X: 15, Y: 8})
	require.NoError(t, err)
	state.PartyState.Inventory.Provisions.Torches.Set(1)
	scene.output.Clear()
	scene.smallMapInputHandler(ebiten.KeyI)
	const framesToSettle = 40
	pumpWhatsNewScene(t, scene, &Game{}, framesToSettle)

	return drawWhatsNewScene(t, scene)
}

func stageWhatsNewSaves(t *testing.T, scene *GameScene) *ebiten.Image {
	saved := time.Date(2026, time.December, 10, 15, 15, 0, 0, time.Local)
	summaries := make([]player_save.SlotSummary, 0, len(player_save.AllSlotIDs()))
	descriptions := []string{"Fresh start", "Before the long road", "Camp by the river"}
	for index, slot := range player_save.AllSlotIDs() {
		summary := player_save.SlotSummary{
			Slot: slot, Status: player_save.SlotEmpty, Revision: "", Problem: "",
			Metadata: player_save.MetadataSummary{},
		}
		if index < len(descriptions) {
			summary.Status = player_save.SlotReady
			summary.Metadata = player_save.MetadataSummary{
				CreatedAt: saved.Add(time.Duration(-index) * time.Hour), PlaythroughID: "p",
				UserDescription: descriptions[index], SnapshotVersion: save_snapshot.CurrentVersion,
				AvatarName: "Avatar", Location: 0, Floor: 0, ActivePartyCount: 3,
				Calendar: save_snapshot.CalendarSnapshot{Year: 139, Month: 4, Day: 5, Hour: 9, Minute: 10, Turns: 0},
			}
		}
		summaries = append(summaries, summary)
	}
	model := buildPlayerSaveBrowserModel(summaries, playerSaveBrowserLoad, "p")

	scene.dialogStack.PushModalDialog(widgets.NewSaveSlotBrowser(model.views, widgets.SaveSlotBrowserConfig{
		Title: "Load Game", PrimaryActionLabel: "Load", CancelActionLabel: "Cancel",
		InitialSelectionID: model.initialSelectionID, NewestLegend: model.newestLegend,
		Keyboard: scene.keyboard, Placement: gameScreenPercents,
		OnPrimary: func(widgets.SaveSlotView) {}, OnCancel: func() {},
	}))

	return drawWhatsNewScene(t, scene)
}

// writeWhatsNewStrip saves one strip of a frame on opaque black: the game
// draws its panels onto a clear screen, which a stored picture must not keep.
func writeWhatsNewStrip(t *testing.T, frame *ebiten.Image, strip image.Rectangle, path string) {
	t.Helper()
	pixels := make([]byte, 4*frame.Bounds().Dx()*frame.Bounds().Dy())
	frame.ReadPixels(pixels)
	source := &image.RGBA{Pix: pixels, Stride: 4 * frame.Bounds().Dx(), Rect: frame.Bounds()}
	flat := image.NewRGBA(image.Rect(0, 0, strip.Dx(), strip.Dy()))
	draw.Draw(flat, flat.Bounds(), image.NewUniform(stdcolor.Black), image.Point{}, draw.Src)
	draw.Draw(flat, flat.Bounds(), source, strip.Min, draw.Over)
	file, err := os.Create(path)
	require.NoError(t, err)
	encoder := png.Encoder{CompressionLevel: png.BestCompression, BufferPool: nil}
	require.NoError(t, encoder.Encode(file, flat))
	require.NoError(t, file.Close())
	t.Log(path)
}
