package journal

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestExcerptsBranchesArchiveDeleteAndAttribution(t *testing.T) {
	conversationID := strings.Repeat("b", 32)
	original := testExchange(conversationID+"-1", "All presented speech")
	original.Passages = append(original.Passages, Passage{Text: "SUMM", Runic: true})
	var first Excerpts
	require.NoError(t, first.Keep(original))
	second := first.Clone()
	second.SetArchived(original.ID, true)
	require.NoError(t, second.AttributeConversation(conversationID, "Iolo"))
	require.True(t, second[0].Archived)
	require.Equal(t, "Iolo", second[0].Speaker)
	require.Equal(t, Excerpts{original}, first)
	second[0].Passages[0].Text = "Changed branch"
	require.Equal(t, original.Passages, first[0].Passages)
	second.Delete(original.ID)
	second.SetArchived(original.ID, false)
	require.Empty(t, second, "stale restore must not resurrect a deletion")
	require.NoError(t, second.AttributeConversation(conversationID, "Iolo"))
	require.Empty(t, second, "attribution cannot capture an unkept exchange")
}

func TestExcerptsKeepRestoresWithoutShorteningSpeechOrLosingName(t *testing.T) {
	older := testExchange("exchange", "Greeting")
	newer := older.Clone()
	newer.Speaker = "Iolo"
	newer.Passages = append(newer.Passages, Passage{Text: " and further speech", Runic: true})
	var excerpts Excerpts
	require.NoError(t, excerpts.Keep(newer))
	excerpts.SetArchived(newer.ID, true)
	require.NoError(t, excerpts.Keep(older))
	require.Equal(t, Excerpts{newer}, excerpts)
	newer.ID, newer.Archived = "another", true
	require.NoError(t, excerpts.Keep(newer))
	require.False(t, excerpts[1].Archived)
	newer.Passages[0].Text = "Mutated caller"
	require.Equal(t, "Greeting", excerpts[1].Passages[0].Text)
}

func TestExcerptsKeepWouldChangeAgreesWithWhatKeepDoes(t *testing.T) {
	kept := testExchange("kept", "Greeting")
	longer := kept.Clone()
	longer.Passages = append(longer.Passages, Passage{Text: " and further speech"})
	named := kept.Clone()
	named.Speaker = "Iolo"
	moved := kept.Clone()
	moved.Location = "Yew"
	shorter := testExchange("kept", "Gr")
	shelved := testExchange("shelved", "Farewell")
	for name, exchange := range map[string]Exchange{
		"the same exchange": kept, "more speech": longer, "a name learned since": named, "another place": moved,
		"less speech": shorter, "an archived exchange": shelved, "a new exchange": testExchange("new", "Hail"),
	} {
		var excerpts Excerpts
		require.NoError(t, excerpts.Keep(kept))
		require.NoError(t, excerpts.Keep(shelved))
		excerpts.SetArchived(shelved.ID, true)
		before := excerpts.Clone()
		would := excerpts.KeepWouldChange(exchange)
		require.NoError(t, excerpts.Keep(exchange))
		require.Equal(t, !reflect.DeepEqual(before, excerpts), would, name)
	}
	var none Excerpts
	require.True(t, none.KeepWouldChange(kept))
	require.NoError(t, none.Keep(kept))
	require.False(t, none.KeepWouldChange(kept), "keeping what is already kept changes nothing")
}

func TestExcerptsLimitsAreTransactionalAndArchiveRetainsCapacity(t *testing.T) {
	excerpts := make(Excerpts, MaxExcerpts)
	for i := range excerpts {
		excerpts[i] = testExchange(fmt.Sprint(i), "Kept speech")
	}
	excerpts.SetArchived("0", true)
	before := excerpts.Clone()
	require.ErrorIs(t, excerpts.Keep(testExchange("overflow", "Extra")), ErrNotebookFull)
	require.Equal(t, before, excerpts)
	excerpts.SetArchived("0", false)
	require.False(t, excerpts[0].Archived)
	require.Error(t, excerpts.Keep(testExchange("bad", "\x00")))
	require.Len(t, excerpts, MaxExcerpts)
	excerpts.Delete("0")
	require.NoError(t, excerpts.Keep(testExchange("new", "Fits now")))
}
