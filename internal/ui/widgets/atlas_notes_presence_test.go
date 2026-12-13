package widgets

import (
	"strings"
	"testing"

	"github.com/bradhannah/UltimaVRedux/internal/config"
	"github.com/bradhannah/UltimaVRedux/internal/journal"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/stretchr/testify/require"
)

// The player's notes are hard to miss: they lead the complete list, their tab
// carries a count, and the notes bar and empty tab explain in words what to do.
func TestAtlasNotesLeadTheListAndExplainTheirKeys(t *testing.T) {
	setQuestJournalTestResolution(t, 1280, 720)
	screen := ebiten.NewImage(1280, 720)
	t.Cleanup(screen.Deallocate)
	empty := atlasCleanupDossier()
	empty.FixUnavailable, empty.FixNeedsNight = "Only at night!", true
	view := NewAtlasViewState()
	view.Filters.Places = journal.AtlasNotePlaces
	dialog := NewAtlasDialog(empty, nil, newWidgetTestKeyboard(0), &view, func() {})
	dialog.SetNoteIntentHandler(func(AtlasNoteIntent) {})
	require.Equal(t, "My Notes (0)", dialog.atlasTabLabel(journal.AtlasNotePlaces))
	var teaching []string
	for _, field := range dialog.detailFields() {
		teaching = append(teaching, strings.TrimSpace(field[0]+" "+field[1]))
	}
	require.Contains(t, teaching, "Ctrl+N while exploring.")
	require.Contains(t, teaching, "By day Configure, Flexible Sextant Use.")
	dialog.row.Reset()
	dialog.drawNotesBar(screen)
	require.Zero(t, dialog.row.GetPanelContentLineCount(), "with nothing to offer the notes bar is not drawn")
	require.NotEmpty(t, dialog.notesRect, "its space stays reserved")
	dialog.buildPositionStatus()
	require.Contains(t, atlasStatusWords(dialog.position), "Only at night!",
		"the position block says in words why New here cannot be used")

	noted := atlasCleanupDossier()
	noted.CurrentFix, noted.FixUnavailable = atlasMeasuredSite(19, 29), ""
	note := journal.AtlasNoteRecord{ID: 7, Label: "Landing", Position: journal.SiteLocation{X: 19, Y: 29}}
	noted.Entries = append(noted.Entries, journal.AtlasEntry{Key: journal.AtlasNoteKey(7), Name: note.Label,
		Kind: "note", Category: journal.AtlasNotes, Note: note})
	view = NewAtlasViewState()
	dialog = NewAtlasDialog(noted, nil, newWidgetTestKeyboard(0), &view, func() {})
	dialog.SetNoteIntentHandler(func(AtlasNoteIntent) {})
	require.Equal(t, journal.AtlasNoteKey(7), dialog.entries[0].Key, "notes lead All instead of trailing every place")
	require.Equal(t, "My Notes (1)", dialog.atlasTabLabel(journal.AtlasNotePlaces))
	dialog.drawNotesBar(screen)
	require.Equal(t, 1, dialog.row.GetPanelContentLineCount())
	for _, hint := range []string{"[N] New here", "[E] Edit", "[D] Delete"} {
		require.Contains(t, dialog.row.GetOutputStr(false), hint,
			"Edit and Delete appear while one of the player's notes is selected")
	}
	dialog.navigate(ebiten.KeyDown)
	dialog.drawNotesBar(screen)
	require.Contains(t, dialog.row.GetOutputStr(false), "[N] New here")
	require.NotContains(t, dialog.row.GetOutputStr(false), "Edit")
	require.NotContains(t, dialog.row.GetOutputStr(false), "Delete")
}

// The bar is one row whose keys keep their gap at every supported size. The
// label shows wherever it fits beside them.
func TestAtlasNotesBarFitsAtEverySize(t *testing.T) {
	for _, size := range config.SupportedWindowResolutions() {
		setQuestJournalTestResolution(t, size.X, size.Y)
		dossier := atlasCleanupDossier()
		note := journal.AtlasNoteRecord{ID: 7, Label: "Landing", Position: journal.SiteLocation{X: 19, Y: 29}}
		dossier.Entries = append(dossier.Entries, journal.AtlasEntry{Key: journal.AtlasNoteKey(7), Name: note.Label,
			Kind: "note", Category: journal.AtlasNotes, Note: note})
		view := NewAtlasViewState()
		dialog := NewAtlasDialog(dossier, nil, newWidgetTestKeyboard(0), &view, func() {})
		dialog.SetNoteIntentHandler(func(AtlasNoteIntent) {})
		screen := ebiten.NewImage(size.X, size.Y)
		dialog.drawNotesBar(screen)
		shown := dialog.row.GetOutputStr(false)
		require.Equal(t, 1, dialog.row.GetPanelContentLineCount(), "%v", size)
		require.Contains(t, shown, "[N] New here  [E] Edit  [D] Delete", "%v: the keys keep their gap", size)
		width, _ := dialog.font.MeasureString(shown)
		require.LessOrEqual(t, width, float64(dialog.notesRect.Dx()), "%v", size)
		if size.X >= 1920 {
			require.Contains(t, shown, "NOTES", "%v: the label shows wherever it fits beside all three keys", size)
		}

		dialog.selection = len(dialog.entries) - 1 // A place: only New here is offered, and the label always fits.
		require.Zero(t, dialog.selectedNoteID())
		dialog.row.Reset()
		dialog.drawNotesBar(screen)
		require.Zero(t, dialog.row.GetPanelContentLineCount(), "%v: no position and no note: no bar", size)
		dialog.dossier.CurrentFix = atlasMeasuredSite(19, 29)
		dialog.drawNotesBar(screen)
		shown = dialog.row.GetOutputStr(false)
		require.Contains(t, shown, "NOTES  [N] New here", "%v", size)
		require.NotContains(t, shown, "Edit", "%v", size)
		screen.Deallocate()
	}
}
