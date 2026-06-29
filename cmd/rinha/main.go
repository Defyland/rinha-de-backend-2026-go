package main

import (
	"errors"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/allanflavio/rinha-de-backend-2026-go/internal/fraudapi"
	"github.com/allanflavio/rinha-de-backend-2026-go/internal/fraudscore"
)

func main() {
	config := loadConfig()

	runtime, err := fraudscore.LoadRuntime(fraudscore.ResourcePaths{
		NormalizationPath: config.normalizationPath,
		MCCRiskPath:       config.mccRiskPath,
		ReferencesPath:    config.referencesPath,
	})
	if err != nil {
		log.Fatal(err)
	}

	server := &http.Server{
		Addr: ":" + config.port,
		Handler: fraudapi.NewHandler(runtime.Service, fraudapi.ReadyPayload{
			Mode:           config.mode,
			ReferenceCount: runtime.ReferenceCount,
		}),
		ReadHeaderTimeout: 2 * time.Second,
		IdleTimeout:       30 * time.Second,
	}

	log.Printf("loaded %d references from %s", runtime.ReferenceCount, config.referencesPath)
	log.Printf("starting fraud scoring HTTP server on :%s", config.port)

	err = server.ListenAndServe()
	if err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}

type config struct {
	port              string
	mode              string
	normalizationPath string
	mccRiskPath       string
	referencesPath    string
}

func loadConfig() config {
	port := envOrDefault("PORT", "9999")
	resourcesDir := envOrDefault("FRAUD_RESOURCES_DIR", filepath.Join("resources", "study"))
	referencesPath := envOrDefault("FRAUD_REFERENCE_PATH", defaultReferencePath(resourcesDir))

	return config{
		port:              port,
		mode:              datasetMode(resourcesDir, referencesPath),
		normalizationPath: envOrDefault("FRAUD_NORMALIZATION_PATH", filepath.Join(resourcesDir, "normalization.json")),
		mccRiskPath:       envOrDefault("FRAUD_MCC_RISK_PATH", filepath.Join(resourcesDir, "mcc_risk.json")),
		referencesPath:    referencesPath,
	}
}

func envOrDefault(key string, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}

	return value
}

func defaultReferencePath(resourcesDir string) string {
	jsonPath := filepath.Join(resourcesDir, "references.json")
	if _, err := os.Stat(jsonPath); err == nil {
		return jsonPath
	}

	gzipPath := filepath.Join(resourcesDir, "references.json.gz")
	if _, err := os.Stat(gzipPath); err == nil {
		return gzipPath
	}

	return jsonPath
}

func datasetMode(resourcesDir string, referencesPath string) string {
	if strings.Contains(resourcesDir, "official") || strings.HasSuffix(referencesPath, ".gz") {
		return "official-compatible"
	}

	return "study"
}
