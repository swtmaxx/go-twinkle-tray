package sun

import (
	"math"
	"testing"
)

func TestShanghaiSolstices(t *testing.T) {
	summer := Compute(2026, 6, 21, 31.23, 121.47, 480)
	if summer.Sunrise == nil || summer.Sunset == nil {
		t.Fatal("expected valid sunrise/sunset in summer")
	}
	if math.Abs(*summer.Sunrise-(4*60+51)) > 12 {
		t.Fatalf("unexpected summer sunrise: %s", FormatMinutes(*summer.Sunrise))
	}
	if math.Abs(*summer.Sunset-(19*60+1)) > 12 {
		t.Fatalf("unexpected summer sunset: %s", FormatMinutes(*summer.Sunset))
	}

	winter := Compute(2026, 12, 21, 31.23, 121.47, 480)
	if winter.Sunrise == nil || winter.Sunset == nil {
		t.Fatal("expected valid sunrise/sunset in winter")
	}
	if math.Abs(*winter.Sunrise-(6*60+49)) > 12 {
		t.Fatalf("unexpected winter sunrise: %s", FormatMinutes(*winter.Sunrise))
	}
}

func TestPolarDayNightAndResolveRuleTime(t *testing.T) {
	polar := Compute(2026, 6, 21, 80.0, 0.0, 0)
	if polar.Sunrise != nil || polar.Sunset != nil {
		t.Fatalf("expected polar day nil sunrise/sunset, got %v / %v", polar.Sunrise, polar.Sunset)
	}
	if _, ok := ResolveRuleTime("sunrise+15", polar); ok {
		t.Fatal("expected sunrise rule unresolved during polar day")
	}

	ev := Compute(2026, 6, 21, 31.23, 121.47, 480)
	if got, ok := ResolveRuleTime("8:5", ev); !ok || got != "08:05" {
		t.Fatalf("expected 08:05, got %q (%v)", got, ok)
	}
	if got, ok := ResolveRuleTime("sunset-30", ev); !ok || got == "" {
		t.Fatalf("expected valid sunset-30, got %q (%v)", got, ok)
	}
	if _, ok := ResolveRuleTime("midnight", ev); ok {
		t.Fatal("expected invalid keyword rejected")
	}
}
