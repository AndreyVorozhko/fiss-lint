package linter

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"fiss-lint/internal/model"
)

func TestCheckFileSize(t *testing.T) {
	t.Run("missing FISS directory returns no issues", func(t *testing.T) {
		tempDir := t.TempDir()
		report := model.NewReport()
		if err := checkFileSize(tempDir, report); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(report.Issues) != 0 {
			t.Errorf("expected 0 issues, got %v", report.Issues)
		}
	})

	t.Run("file exactly at 32 KiB threshold passes", func(t *testing.T) {
		tempDir := t.TempDir()
		fissDir := filepath.Join(tempDir, "FISS")
		if err := os.MkdirAll(fissDir, 0755); err != nil {
			t.Fatal(err)
		}
		content := bytes.Repeat([]byte("a"), int(maxRecommendedFileSizeBytes))
		if err := os.WriteFile(filepath.Join(fissDir, "exact.md"), content, 0644); err != nil {
			t.Fatal(err)
		}

		report := model.NewReport()
		if err := checkFileSize(tempDir, report); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if report.WarningsCount() != 0 || report.ErrorsCount() != 0 {
			t.Errorf("expected 0 warnings and 0 errors, got %v", report.Issues)
		}
	})

	t.Run("file over 32 KiB emits FISS-R017 warning", func(t *testing.T) {
		tempDir := t.TempDir()
		docDir := filepath.Join(tempDir, "FISS", "knowledge", "project")
		if err := os.MkdirAll(docDir, 0755); err != nil {
			t.Fatal(err)
		}
		oversized := bytes.Repeat([]byte("x"), int(maxRecommendedFileSizeBytes)+1)
		if err := os.WriteFile(filepath.Join(docDir, "huge.md"), oversized, 0644); err != nil {
			t.Fatal(err)
		}

		report := model.NewReport()
		if err := checkFileSize(tempDir, report); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if report.ErrorsCount() != 0 {
			t.Errorf("expected 0 errors, got %d: %v", report.ErrorsCount(), report.Issues)
		}
		if report.WarningsCount() != 1 {
			t.Fatalf("expected 1 warning, got %d: %v", report.WarningsCount(), report.Issues)
		}
		iss := report.Issues[0]
		if iss.RuleID != "FISS-R017" {
			t.Errorf("expected rule ID FISS-R017, got %s", iss.RuleID)
		}
		if iss.Severity != model.SeverityWarning {
			t.Errorf("expected SeverityWarning, got %v", iss.Severity)
		}
		if iss.FilePath != "FISS/knowledge/project/huge.md" {
			t.Errorf("expected path FISS/knowledge/project/huge.md, got %s", iss.FilePath)
		}
		if !strings.Contains(iss.Message, "32769 bytes") {
			t.Errorf("expected byte count in message, got %q", iss.Message)
		}
	})

	t.Run("ignores non-markdown and hidden files", func(t *testing.T) {
		tempDir := t.TempDir()
		fissDir := filepath.Join(tempDir, "FISS")
		hiddenDir := filepath.Join(fissDir, ".hidden")
		if err := os.MkdirAll(hiddenDir, 0755); err != nil {
			t.Fatal(err)
		}
		oversized := bytes.Repeat([]byte("z"), int(maxRecommendedFileSizeBytes)+1024)
		if err := os.WriteFile(filepath.Join(fissDir, "diagram.svg"), oversized, 0644); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(fissDir, ".secret.md"), oversized, 0644); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(hiddenDir, "ignored.md"), oversized, 0644); err != nil {
			t.Fatal(err)
		}

		report := model.NewReport()
		if err := checkFileSize(tempDir, report); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(report.Issues) != 0 {
			t.Errorf("expected 0 issues for non-markdown and hidden files, got %v", report.Issues)
		}
	})
}

func TestLint_FileSizeWarningIntegration(t *testing.T) {
	tempDir := t.TempDir()
	fissDir := filepath.Join(tempDir, "FISS")
	if err := os.MkdirAll(fissDir, 0755); err != nil {
		t.Fatal(err)
	}

	indexContent := `# Root Index
- [Bootstrap](BOOTSTRAP.md)
  Read when: beginning work.
- [Standard](https://fiss.vorozhko.ru/v1.0.0/llms.txt)
  Read when: checking conformance.
`
	if err := os.WriteFile(filepath.Join(fissDir, "INDEX.md"), []byte(indexContent), 0644); err != nil {
		t.Fatal(err)
	}
	bootstrapContent := append([]byte("# Bootstrap\n"), bytes.Repeat([]byte("b"), int(maxRecommendedFileSizeBytes)+10)...)
	if err := os.WriteFile(filepath.Join(fissDir, "BOOTSTRAP.md"), bootstrapContent, 0644); err != nil {
		t.Fatal(err)
	}

	report, err := New().Lint(tempDir)
	if err != nil {
		t.Fatalf("unexpected lint error: %v", err)
	}
	if report.ErrorsCount() != 0 {
		t.Errorf("expected 0 errors, got %d: %v", report.ErrorsCount(), report.Issues)
	}
	if report.WarningsCount() != 1 || report.Issues[0].RuleID != "FISS-R017" {
		t.Errorf("expected exactly 1 FISS-R017 warning, got %v", report.Issues)
	}
}
