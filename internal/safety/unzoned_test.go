package safety

import (
	"strings"
	"testing"
)

// TestHoistsOutsideEveryZone covers a rig where not every hoist is interlocked.
// Zones are only declared for hoists that share air above the stage, so a house
// rig normally has a few - an orchestra pit lift, an iron - that share air with
// nothing and may move alongside anything else.
func TestHoistsOutsideEveryZone(t *testing.T) {
	// PIT is interlocked with nothing, so it may move while LX1 is moving.
	report, _, r := check(t, `HOIST LX1 LINE 4  LOW 0.5 HIGH 14.0 SPEED 1.20 ACCEL 0.60 CAPACITY 500 PARK 12.0
HOIST LX2 LINE 8  LOW 0.5 HIGH 14.0 SPEED 1.20 ACCEL 0.60 CAPACITY 500 PARK 12.0
HOIST PIT LINE 20 LOW 0.5 HIGH 4.00 SPEED 0.40 ACCEL 0.20 CAPACITY 900 PARK 2.0
ZONE  midstage LX1 LX2
CUE 10
MOVE PIT TO 0.60 IN 10.0
CUE 20 ONCUE 10 AFTER 2.0
MOVE LX1 TO 6.00 IN 10.0
CUE 30 ONEND 20 AFTER 1.0
MOVE PIT TO 2.00 IN 10.0
CUE 40 ONCUE 30 AFTER 2.0
MOVE LX1 TO 12.00 IN 10.0
`)
	if r.ZoneOf("PIT") != nil {
		t.Fatal("PIT is interlocked with nothing")
	}
	if loose := r.Unzoned(); len(loose) != 1 || loose[0] != "PIT" {
		t.Fatalf("the loose hoists are %v", loose)
	}
	if counts(report)["interlock"] != 0 {
		t.Fatalf("a hoist outside every zone shares air with nobody, got %+v", report.Findings)
	}
	if !report.Clean() {
		t.Fatalf("this show should be clear, got %+v", report.Findings)
	}

	// Two hoists that are both loose may also move together.
	both, _, _ := check(t, `HOIST LX1 LINE 4  LOW 0.5 HIGH 14.0 SPEED 1.20 ACCEL 0.60 CAPACITY 500 PARK 12.0
HOIST LX2 LINE 8  LOW 0.5 HIGH 14.0 SPEED 1.20 ACCEL 0.60 CAPACITY 500 PARK 12.0
HOIST PIT LINE 20 LOW 0.5 HIGH 4.00 SPEED 0.40 ACCEL 0.20 CAPACITY 900 PARK 2.0
HOIST IRN LINE 1  LOW 0.5 HIGH 8.00 SPEED 0.50 ACCEL 0.25 CAPACITY 900 PARK 8.0
ZONE  midstage LX1 LX2
CUE 10
MOVE PIT TO 0.60 IN 10.0
MOVE IRN TO 1.00 IN 12.0
CUE 20 ONEND 10 AFTER 1.0
MOVE PIT TO 2.00 IN 10.0
MOVE IRN TO 8.00 IN 12.0
`)
	if counts(both)["interlock"] != 0 {
		t.Fatalf("two loose hoists share air with nobody, got %+v", both.Findings)
	}

	// A loose hoist is still judged by every other rule.
	watched, _, _ := check(t, `HOIST LX1 LINE 4  LOW 0.5 HIGH 14.0 SPEED 1.20 ACCEL 0.60 CAPACITY 500 PARK 12.0
HOIST LX2 LINE 8  LOW 0.5 HIGH 14.0 SPEED 1.20 ACCEL 0.60 CAPACITY 500 PARK 12.0
HOIST PIT LINE 20 LOW 0.5 HIGH 4.00 SPEED 0.40 ACCEL 0.20 CAPACITY 900 PARK 2.0
LOAD  PIT 1100 AS pit-lift-and-piano
ZONE  midstage LX1 LX2
CUE 10
MOVE PIT TO 0.20 IN 12.0
`)
	fired := strings.Join(watched.Fired(), ",")
	for _, want := range []string{"travel", "load", "park"} {
		if !strings.Contains(fired, want) {
			t.Fatalf("a loose hoist should still be judged by the %s rule, fired %q (%+v)",
				want, fired, watched.Findings)
		}
	}
	if counts(watched)["interlock"] != 0 {
		t.Fatalf("a loose hoist still shares air with nobody, got %+v", watched.Findings)
	}
}
