package hint_event

import (
	"slices"
	"spored/internal/utilities/out"
	"testing"
)

func TestHintCollectsContributions(t *testing.T) {
	ctx := Hint("example.guide sta", "example.guide sta", "/work", "caller", "example.guide")
	var contributorContext IHintContext = ctx
	contributorContext.AppendHint(out.Pair("description", "Check status"))
	contributorContext.AppendHint(out.Array("completions", []string{"status"}))

	hints := ctx.Hints()
	if len(hints) != 2 {
		t.Fatalf("got %d hints, want 2", len(hints))
	}
	hints[0] = hints[1]

	var got []string
	for _, entry := range ctx.Hints() {
		got = append(got, entry.String())
	}
	want := []string{`description="Check status"`, out.Array("completions", []string{"status"}).String()}
	if !slices.Equal(got, want) {
		t.Fatalf("collected hints = %v, want %v", got, want)
	}
}
