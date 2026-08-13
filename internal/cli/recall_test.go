package cli

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ghostlygawd/amber/internal/config"
	"github.com/ghostlygawd/amber/internal/embed"
	"github.com/ghostlygawd/amber/internal/search"
	"github.com/ghostlygawd/amber/internal/store"
)

func TestNoMatchGuidanceExplainsBM25Recovery(t *testing.T) {
	got := noMatchGuidance(recallModeLexical, false)
	for _, want := range []string{"BM25-only lexical search", "project-specific terms", "amber doctor --fetch-model"} {
		if !strings.Contains(got, want) {
			t.Fatalf("guidance %q does not contain %q", got, want)
		}
	}
}

func TestNoMatchGuidanceExplainsHybridMode(t *testing.T) {
	got := noMatchGuidance(recallModeHybrid, true)
	for _, want := range []string{"hybrid semantic + BM25 search", "broaden the filters", "amber browse"} {
		if !strings.Contains(got, want) {
			t.Fatalf("guidance %q does not contain %q", got, want)
		}
	}
	if strings.Contains(got, "fetch-model") {
		t.Fatalf("semantic guidance incorrectly recommends model setup: %q", got)
	}
}

func TestRecallModeRequiresSuccessfulQueryEmbedding(t *testing.T) {
	s, err := store.Create(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	req := search.Request{Query: "terms absent from an empty store"}

	_, got, err := recallOne(s, failingEmbedder{}, req)
	if err != nil {
		t.Fatal(err)
	}
	if got != recallModeLexical {
		t.Fatalf("failed query embedding mode = %q, want %q", got, recallModeLexical)
	}

	_, got, err = recallOne(s, embed.NewHash(8), req)
	if err != nil {
		t.Fatal(err)
	}
	if got != recallModeHybrid {
		t.Fatalf("successful query embedding mode = %q, want %q", got, recallModeHybrid)
	}

	_, got, err = recallOne(s, embed.NewHash(8), search.Request{
		Query:  "terms absent from an empty store",
		Entity: "missing-entity",
	})
	if err != nil {
		t.Fatal(err)
	}
	if got != recallModeHybrid {
		t.Fatalf("filtered semantic-store mode = %q, want %q", got, recallModeHybrid)
	}
}

func TestHistoryDoesNotCountAsNarrowingFilter(t *testing.T) {
	if hasRecallFilters(search.Request{History: true}) {
		t.Fatal("--history expands recall and must not trigger filter-broadening guidance")
	}
}

func TestEmptyRecallMachineFormatsRemainSilent(t *testing.T) {
	tests := []struct {
		format string
		want   string
	}{
		{format: "json", want: "[]\n"},
		{format: "context", want: ""},
	}
	for _, tt := range tests {
		t.Run(tt.format, func(t *testing.T) {
			got := runEmptyRecallCommand(t, tt.format)
			if got != tt.want {
				t.Fatalf("empty %s output = %q, want %q", tt.format, got, tt.want)
			}
		})
	}
}

func runEmptyRecallCommand(t *testing.T, format string) string {
	t.Helper()
	projectDir := t.TempDir()
	storeDir := filepath.Join(projectDir, ".amber")
	s, err := store.Create(storeDir)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	cfg := config.Default()
	cfg.Embedding.Provider = "none"
	if err := config.Save(storeDir, cfg); err != nil {
		t.Fatal(err)
	}

	oldDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(projectDir); err != nil {
		t.Fatal(err)
	}
	oldScope, oldFormat := flagScope, flagFormat
	flagScope, flagFormat = "", format
	t.Cleanup(func() {
		flagScope, flagFormat = oldScope, oldFormat
		_ = os.Chdir(oldDir)
	})

	out, err := os.CreateTemp(t.TempDir(), "recall-output-*")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = out.Close() })
	oldStdout := os.Stdout
	os.Stdout = out
	t.Cleanup(func() { os.Stdout = oldStdout })

	cmd := cmdRecall()
	cmd.SetArgs([]string{"terms absent from an empty store"})
	if err := cmd.Execute(); err != nil {
		t.Fatal(err)
	}
	if err := out.Close(); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(out.Name())
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

type failingEmbedder struct{}

func (failingEmbedder) Name() string { return "failing" }
func (failingEmbedder) Dims() int    { return 8 }
func (failingEmbedder) Embed(string) ([]float32, error) {
	return nil, errors.New("embedding unavailable")
}
func (failingEmbedder) EmbedBatch([]string) ([][]float32, error) {
	return nil, errors.New("embedding unavailable")
}
