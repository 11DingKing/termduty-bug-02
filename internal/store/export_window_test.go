package store_test

import (
	"context"
	"testing"
	"time"

	"termduty/internal/domain"
	"termduty/internal/store"
)

func TestReadingExportHonorsUpperTimeBound(t *testing.T) {
	st, _ := newTestStore(t)
	c := mustCollector(t, st, "EW1")
	base := time.Date(2026, 8, 18, 10, 0, 0, 0, time.UTC)
	mustReading(t, st, c.ID, base, 1)
	mustReading(t, st, c.ID, base.Add(time.Hour), 2)
	var got []domain.Reading
	err := st.Readings().Export(context.Background(), store.ReadingFilter{
		CollectorID: c.ID, To: base.Add(5 * time.Minute),
	}, func(rd domain.Reading) error {
		got = append(got, rd)
		return nil
	})
	if err != nil || len(got) != 1 || got[0].QueueCount != 1 {
		t.Fatalf("export got=%d rows=%v err=%v, want only the bounded reading", len(got), got, err)
	}
}
