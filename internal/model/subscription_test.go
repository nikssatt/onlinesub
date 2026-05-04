package model

import "testing"

func TestParseMonth(t *testing.T) {
	t.Parallel()

	got, err := ParseMonth("07-2025")
	if err != nil {
		t.Fatalf("ParseMonth returned error: %v", err)
	}
	if FormatMonth(got) != "07-2025" {
		t.Fatalf("expected 07-2025, got %s", FormatMonth(got))
	}

	for _, value := range []string{"7-2025", "13-2025", "2025-07", ""} {
		if _, err := ParseMonth(value); err == nil {
			t.Fatalf("expected error for %q", value)
		}
	}
}

func TestMonthsInclusive(t *testing.T) {
	t.Parallel()

	from, _ := ParseMonth("07-2025")
	to, _ := ParseMonth("12-2025")
	if got := MonthsInclusive(from, to); got != 6 {
		t.Fatalf("expected 6, got %d", got)
	}
}
