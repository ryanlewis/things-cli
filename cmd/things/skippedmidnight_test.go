package main

import (
	"fmt"
	"testing"
	"time"

	"github.com/ryanlewis/things-cli/internal/clock"
	"github.com/ryanlewis/things-cli/internal/model"
)

// skippedDay is a day with no local midnight in Santiago: the clocks go from
// 23:59 on 5 Sep 2026 straight to 01:00 on the 6th.
const skippedDay = model.ThingsDate(2026<<16 | 9<<12 | 6<<7)

// inSantiago sets the local zone to Santiago and the clock to noon on
// 1 Sep 2026, before the change.
func inSantiago(t *testing.T) {
	t.Helper()
	loc, err := time.LoadLocation("America/Santiago")
	if err != nil {
		t.Skipf("no zone data: %v", err)
	}
	prev := time.Local
	time.Local = loc
	t.Cleanup(func() { time.Local = prev })
	t.Cleanup(clock.Pin(time.Date(2026, 9, 1, 12, 0, 0, 0, loc)))
}

// An add Things filed on the day --when names is confirmed, though that day
// has no midnight. The day was read as the one before, so the add exited
// non-zero as misfiled.
func TestAddWhenOnDayWithNoMidnight(t *testing.T) {
	for _, when := range []string{"2026-09-06", "2026-09-06@09:00", "2026-09-06T09:00"} {
		t.Run(when, func(t *testing.T) {
			inSantiago(t)
			fastVerify(t)
			database, sqlDB := seedWritable(t)
			stubExecAdding(t, sqlDB, createdRow{
				uuid: "new-1", title: "Call bank",
				extra: fmt.Sprintf("start = 2, startDate = %d", int64(skippedDay)),
			})
			if _, err := runOut(t, database, "add", "Call bank", "--when", when); err != nil {
				t.Errorf("add --when %s: %v", when, err)
			}
		})
	}
}

// Setting the deadline an item already has is no change on such a day too,
// so the edit does not wait for a modification Things never records.
func TestDeadlineUnchangedOnDayWithNoMidnight(t *testing.T) {
	inSantiago(t)
	have := skippedDay
	if !deadlineUnchanged("2026-09-06", &have) {
		t.Error("the same deadline counts as a change")
	}
	before := skippedDay.AddDays(-1)
	if deadlineUnchanged("2026-09-06", &before) {
		t.Error("the day before counts as the same deadline")
	}
}
