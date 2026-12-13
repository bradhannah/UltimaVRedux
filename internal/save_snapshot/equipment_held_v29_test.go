package save_snapshot

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

func equipmentHeldSnapshot() SaveSnapshot {
	snapshot := validSnapshot()
	snapshot.EquipmentHeld = []int{0, 7, EquipmentCount - 1}

	return snapshot
}

func TestV29EquipmentHeldPromotesRoundTripsAndRejects(t *testing.T) {
	schema, _ := compileCurrentNativeSaveSchema(t)
	requireV23RoundTrip(t, schema, validSnapshot())
	requireV23RoundTrip(t, schema, equipmentHeldSnapshot())

	data, err := EncodeCanonical(validEnvelope(equipmentHeldSnapshot()))
	require.NoError(t, err)
	var document map[string]any
	require.NoError(t, json.Unmarshal(data, &document))
	body := document["snapshot"].(map[string]any)
	kept := body["equipmentHeld"]
	delete(body, "equipmentHeld")
	missing, err := json.Marshal(document)
	require.NoError(t, err)
	_, err = Decode(missing)
	require.Error(t, err, "current saves must carry equipmentHeld")
	require.Error(t, schema.Validate(document))
	body["equipmentHeld"] = kept

	body["version"] = 28
	admitted, err := json.Marshal(document)
	require.NoError(t, err)
	_, err = Decode(admitted)
	require.Error(t, err, "frozen v28 must not admit a held-equipment record")
	delete(body, "equipmentHeld")
	old, err := json.Marshal(document)
	require.NoError(t, err)
	decoded, err := Decode(old)
	require.NoError(t, err)
	require.Equal(t, CurrentVersion, decoded.Snapshot.Version)
	require.Empty(t, decoded.Snapshot.EquipmentHeld, "an older save carries no record; loading rebuilds it from what the party holds")

	for name, kinds := range map[string][]int{
		"unsorted":       {7, 0},
		"repeated":       {7, 7},
		"negative":       {-1},
		"past equipment": {EquipmentCount},
	} {
		t.Run(name, func(t *testing.T) {
			bad := validSnapshot()
			bad.EquipmentHeld = kinds
			_, encodeErr := EncodeCanonical(validEnvelope(bad))
			require.Error(t, encodeErr)
			raw, marshalErr := json.Marshal(validEnvelope(bad))
			require.NoError(t, marshalErr)
			_, decodeErr := Decode(raw)
			require.Error(t, decodeErr)
			require.Error(t, schema.Validate(decodeJSONSchemaInstance(t, raw)))
		})
	}
}
