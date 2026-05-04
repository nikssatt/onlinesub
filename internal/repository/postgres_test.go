package repository

import "testing"

func TestBuildListQueryWithFilters(t *testing.T) {
	t.Parallel()

	query, args := buildListQuery(Filter{ServiceName: "Yandex Plus", Limit: 10}, false)
	if len(args) != 3 {
		t.Fatalf("expected 3 args, got %d", len(args))
	}
	if args[0] != "Yandex Plus" || args[1] != 10 || args[2] != 0 {
		t.Fatalf("unexpected args: %#v", args)
	}
	if query == "" {
		t.Fatal("expected query")
	}
}
