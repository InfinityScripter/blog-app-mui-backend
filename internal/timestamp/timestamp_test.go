package timestamp

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestTimestampMarshalJSON(t *testing.T) {
	moscow := time.FixedZone("MSK", 3*60*60)

	cases := []struct {
		name   string
		moment time.Time
		want   string
	}{
		{name: "whole second", moment: time.Date(2026, 12, 22, 10, 0, 0, 0, time.UTC), want: `"2026-12-22T10:00:00.000Z"`},
		{
			name:   "microseconds are cut",
			moment: time.Date(2026, 12, 22, 10, 0, 0, 649_999_000, time.UTC),
			want:   `"2026-12-22T10:00:00.649Z"`,
		},
		{name: "other zone", moment: time.Date(2026, 12, 22, 13, 0, 0, 0, moscow), want: `"2026-12-22T10:00:00.000Z"`},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			data, err := json.Marshal(New(tc.moment))

			require.NoError(t, err)
			require.Equal(t, tc.want, string(data))
		})
	}
}

func TestTimestampUnmarshalJSON(t *testing.T) {
	var full, date, broken Timestamp

	require.NoError(t, json.Unmarshal([]byte(`"2024-05-13T00:00:00.000Z"`), &full))
	require.NoError(t, json.Unmarshal([]byte(`"2024-05-13"`), &date))
	require.True(t, full.Equal(date.Time))
	require.Error(t, json.Unmarshal([]byte(`"yesterday"`), &broken))
}
