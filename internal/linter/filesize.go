package linter

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"fiss-lint/internal/model"
)

// maxRecommendedFileSizeBytes defines the recommended maximum size for Markdown files
// inside FISS/ (32 KiB). Files exceeding this threshold emit a FISS-R017 warning to
// encourage decomposing large single documents into composite areas.
const maxRecommendedFileSizeBytes int64 = 32 * 1024

// checkFileSize validates rule FISS-R017: Markdown files inside FISS/ SHOULD stay
// within the recommended maximum size (32 KiB). Oversized files produce a Warning.
func checkFileSize(projectRoot string, report *model.Report) error {
	if projectRoot == "" {
		projectRoot = "."
	}

	fissDir := filepath.Join(projectRoot, "FISS")
	if _, err := os.Stat(fissDir); os.IsNotExist(err) {
		return nil
	}

	return filepath.WalkDir(fissDir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			if os.IsNotExist(err) {
				return nil
			}
			return fmt.Errorf("walking %s: %w", path, err)
		}

		if strings.HasPrefix(d.Name(), ".") {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}

		if d.IsDir() || !strings.HasSuffix(strings.ToLower(d.Name()), ".md") {
			return nil
		}

		info, statErr := os.Stat(path)
		if statErr != nil {
			// Skip broken symlinks or files removed during traversal.
			if os.IsNotExist(statErr) {
				return nil
			}
			return fmt.Errorf("stat %s: %w", path, statErr)
		}
		if info.IsDir() {
			return nil
		}

		if info.Size() > maxRecommendedFileSizeBytes {
			relPath, relErr := filepath.Rel(projectRoot, path)
			if relErr != nil {
				relPath = path
			}
			relPath = filepath.ToSlash(filepath.Clean(relPath))

			report.Add(model.Issue{
				RuleID:   "FISS-R017",
				Severity: model.SeverityWarning,
				FilePath: relPath,
				Line:     0,
				Message: fmt.Sprintf(
					"file size %d bytes exceeds recommended maximum of %d bytes (32 KiB); consider splitting into a composite area",
					info.Size(),
					maxRecommendedFileSizeBytes,
				),
			})
		}

		return nil
	})
}
