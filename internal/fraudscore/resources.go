package fraudscore

import (
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

func LoadRuntime(paths ResourcePaths) (Runtime, error) {
	normalization, err := LoadNormalization(paths.NormalizationPath)
	if err != nil {
		return Runtime{}, err
	}

	mccRisk, err := LoadMCCRisk(paths.MCCRiskPath)
	if err != nil {
		return Runtime{}, err
	}

	vectorizer, err := NewVectorizer(normalization, mccRisk)
	if err != nil {
		return Runtime{}, err
	}

	references, err := LoadReferences(paths.ReferencesPath)
	if err != nil {
		return Runtime{}, err
	}

	searcher, err := NewExactSearcher(references)
	if err != nil {
		return Runtime{}, err
	}

	return Runtime{
		Service:        NewService(vectorizer, searcher),
		ReferenceCount: len(references),
	}, nil
}

func LoadNormalization(path string) (Normalization, error) {
	var normalization Normalization

	if err := decodeJSONFile(path, &normalization); err != nil {
		return Normalization{}, fmt.Errorf("load normalization %s: %w", filepath.Clean(path), err)
	}

	if err := normalization.Validate(); err != nil {
		return Normalization{}, err
	}

	return normalization, nil
}

func LoadMCCRisk(path string) (map[string]float64, error) {
	mccRisk := map[string]float64{}

	if err := decodeJSONFile(path, &mccRisk); err != nil {
		return nil, fmt.Errorf("load mcc risk %s: %w", filepath.Clean(path), err)
	}

	return mccRisk, nil
}

func LoadReferences(path string) ([]Reference, error) {
	reader, err := openJSONReader(path)
	if err != nil {
		return nil, fmt.Errorf("open references %s: %w", filepath.Clean(path), err)
	}
	defer func() {
		_ = reader.Close()
	}()

	decoder := json.NewDecoder(reader)

	token, err := decoder.Token()
	if err != nil {
		return nil, fmt.Errorf("read references array start: %w", err)
	}

	delimiter, ok := token.(json.Delim)
	if !ok || delimiter != '[' {
		return nil, fmt.Errorf("references payload must be a JSON array")
	}

	references := make([]Reference, 0, 128)
	for decoder.More() {
		var payload struct {
			Vector []float64 `json:"vector"`
			Label  string    `json:"label"`
		}

		if err := decoder.Decode(&payload); err != nil {
			return nil, fmt.Errorf("decode reference entry: %w", err)
		}

		if len(payload.Vector) != VectorDimensions {
			return nil, fmt.Errorf("reference vector must have %d dimensions, got %d", VectorDimensions, len(payload.Vector))
		}

		if payload.Label != LabelLegit && payload.Label != LabelFraud {
			return nil, fmt.Errorf("reference label must be %q or %q, got %q", LabelLegit, LabelFraud, payload.Label)
		}

		var vector Vector
		for index, value := range payload.Vector {
			vector[index] = float32(value)
		}

		references = append(references, Reference{
			Vector: vector,
			Label:  payload.Label,
		})
	}

	token, err = decoder.Token()
	if err != nil {
		return nil, fmt.Errorf("read references array end: %w", err)
	}

	delimiter, ok = token.(json.Delim)
	if !ok || delimiter != ']' {
		return nil, fmt.Errorf("references payload must end with a JSON array delimiter")
	}

	if len(references) < NeighborCount {
		return nil, fmt.Errorf("references dataset must contain at least %d entries, got %d", NeighborCount, len(references))
	}

	return references, nil
}

func (n Normalization) Validate() error {
	invalid := []struct {
		name  string
		value float64
	}{
		{name: "max_amount", value: n.MaxAmount},
		{name: "max_installments", value: n.MaxInstallments},
		{name: "amount_vs_avg_ratio", value: n.AmountVsAvgRatio},
		{name: "max_minutes", value: n.MaxMinutes},
		{name: "max_km", value: n.MaxKM},
		{name: "max_tx_count_24h", value: n.MaxTXCount24H},
		{name: "max_merchant_avg_amount", value: n.MaxMerchantAvgAmount},
	}

	for _, item := range invalid {
		if item.value <= 0 {
			return fmt.Errorf("normalization constant %q must be greater than zero", item.name)
		}
	}

	return nil
}

func decodeJSONFile(path string, destination any) error {
	reader, err := openJSONReader(path)
	if err != nil {
		return err
	}
	defer func() {
		_ = reader.Close()
	}()

	decoder := json.NewDecoder(reader)
	if err := decoder.Decode(destination); err != nil {
		return err
	}

	return nil
}

func openJSONReader(path string) (io.ReadCloser, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}

	if strings.HasSuffix(path, ".gz") {
		gzipReader, err := gzip.NewReader(file)
		if err != nil {
			_ = file.Close()
			return nil, err
		}

		return &gzipReadCloser{
			Reader: gzipReader,
			file:   file,
		}, nil
	}

	return file, nil
}

type gzipReadCloser struct {
	*gzip.Reader
	file *os.File
}

func (g *gzipReadCloser) Close() error {
	readerErr := g.Reader.Close()
	fileErr := g.file.Close()
	if readerErr != nil {
		return readerErr
	}

	return fileErr
}
