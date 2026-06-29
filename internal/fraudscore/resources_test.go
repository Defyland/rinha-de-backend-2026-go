package fraudscore

import (
	"compress/gzip"
	"os"
	"path/filepath"
	"testing"
)

func TestLoadReferencesSupportsPlainJSONAndGzip(t *testing.T) {
	t.Parallel()

	payload := `[{"vector":[0.01,0.0833,0.05,0.8261,0.1667,-1,-1,0.0432,0.25,0,1,0,0.2,0.0416],"label":"legit"},{"vector":[0.5796,0.9167,1,0.0435,0,0.0056,0.4394,0.4598,0.4,1,0,1,0.85,0.0032],"label":"fraud"},{"vector":[0.0035,0.1667,0.05,0.4783,0.8333,0.2264,0.001,0.0488,0.05,0,1,0,0.15,0.0231],"label":"legit"},{"vector":[0.9708,1,1,0.1304,0.3333,-1,-1,0.6657,1,1,0,1,0.75,0.0077],"label":"fraud"},{"vector":[0.0092,0.0833,0.05,0.6522,1,0.0417,0.0116,0.0025,0.1,0,1,0,0.15,0.0101],"label":"legit"}]`

	tempDir := t.TempDir()
	plainPath := filepath.Join(tempDir, "references.json")
	gzipPath := filepath.Join(tempDir, "references.json.gz")

	if err := os.WriteFile(plainPath, []byte(payload), 0o644); err != nil {
		t.Fatalf("write plain references: %v", err)
	}

	file, err := os.Create(gzipPath)
	if err != nil {
		t.Fatalf("create gzip references: %v", err)
	}

	writer := gzip.NewWriter(file)
	if _, err := writer.Write([]byte(payload)); err != nil {
		t.Fatalf("write gzip payload: %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("close gzip writer: %v", err)
	}
	if err := file.Close(); err != nil {
		t.Fatalf("close gzip file: %v", err)
	}

	plainReferences, err := LoadReferences(plainPath)
	if err != nil {
		t.Fatalf("load plain references: %v", err)
	}

	gzipReferences, err := LoadReferences(gzipPath)
	if err != nil {
		t.Fatalf("load gzip references: %v", err)
	}

	if len(plainReferences) != len(gzipReferences) {
		t.Fatalf("expected equal reference counts, got %d and %d", len(plainReferences), len(gzipReferences))
	}

	if plainReferences[1].Label != LabelFraud {
		t.Fatalf("expected second plain reference to be fraud, got %q", plainReferences[1].Label)
	}

	if gzipReferences[0].Label != LabelLegit {
		t.Fatalf("expected first gzip reference to be legit, got %q", gzipReferences[0].Label)
	}
}

func TestLoadRuntimeFromStudyResources(t *testing.T) {
	t.Parallel()

	runtime, err := LoadRuntime(studyResourcePaths())
	if err != nil {
		t.Fatalf("load runtime: %v", err)
	}

	if runtime.ReferenceCount != 20 {
		t.Fatalf("expected 20 study references, got %d", runtime.ReferenceCount)
	}
}

func studyResourcePaths() ResourcePaths {
	root := filepath.Join("..", "..", "resources", "study")

	return ResourcePaths{
		NormalizationPath: filepath.Join(root, "normalization.json"),
		MCCRiskPath:       filepath.Join(root, "mcc_risk.json"),
		ReferencesPath:    filepath.Join(root, "references.json"),
	}
}
