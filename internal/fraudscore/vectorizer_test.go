package fraudscore

import "testing"

func TestVectorizeMatchesOfficialLegitExample(t *testing.T) {
	t.Parallel()

	vectorizer, err := NewVectorizer(officialNormalization(), officialMCCRisk())
	if err != nil {
		t.Fatalf("new vectorizer: %v", err)
	}

	vector, err := vectorizer.Vectorize(FraudScoreRequest{
		ID: "tx-1329056812",
		Transaction: Transaction{
			Amount:       41.12,
			Installments: 2,
			RequestedAt:  "2026-03-11T18:45:53Z",
		},
		Customer: Customer{
			AvgAmount:      82.24,
			TXCount24H:     3,
			KnownMerchants: []string{"MERC-003", "MERC-016"},
		},
		Merchant: Merchant{
			ID:        "MERC-016",
			MCC:       "5411",
			AvgAmount: 60.25,
		},
		Terminal: Terminal{
			IsOnline:    false,
			CardPresent: true,
			KMFromHome:  29.2331036248,
		},
	})
	if err != nil {
		t.Fatalf("vectorize legit example: %v", err)
	}

	assertVectorClose(t, vector, Vector{
		0.0041, 0.1667, 0.05, 0.7826, 0.3333, -1, -1, 0.0292, 0.15, 0, 1, 0, 0.15, 0.006,
	})
}

func TestVectorizeMatchesOfficialFraudExample(t *testing.T) {
	t.Parallel()

	vectorizer, err := NewVectorizer(officialNormalization(), officialMCCRisk())
	if err != nil {
		t.Fatalf("new vectorizer: %v", err)
	}

	vector, err := vectorizer.Vectorize(FraudScoreRequest{
		ID: "tx-3330991687",
		Transaction: Transaction{
			Amount:       9505.97,
			Installments: 10,
			RequestedAt:  "2026-03-14T05:15:12Z",
		},
		Customer: Customer{
			AvgAmount:      81.28,
			TXCount24H:     20,
			KnownMerchants: []string{"MERC-008", "MERC-007", "MERC-005"},
		},
		Merchant: Merchant{
			ID:        "MERC-068",
			MCC:       "7802",
			AvgAmount: 54.86,
		},
		Terminal: Terminal{
			IsOnline:    false,
			CardPresent: true,
			KMFromHome:  952.27,
		},
	})
	if err != nil {
		t.Fatalf("vectorize fraud example: %v", err)
	}

	assertVectorClose(t, vector, Vector{
		0.9506, 0.8333, 1, 0.2174, 0.8333, -1, -1, 0.9523, 1, 0, 1, 1, 0.75, 0.0055,
	})
}

func TestVectorizeRejectsInvalidTimestamp(t *testing.T) {
	t.Parallel()

	vectorizer, err := NewVectorizer(officialNormalization(), officialMCCRisk())
	if err != nil {
		t.Fatalf("new vectorizer: %v", err)
	}

	_, err = vectorizer.Vectorize(FraudScoreRequest{
		Transaction: Transaction{RequestedAt: "not-a-time"},
	})
	if err == nil {
		t.Fatal("expected invalid timestamp error")
	}

	if _, ok := err.(*ValidationError); !ok {
		t.Fatalf("expected validation error, got %T", err)
	}
}

func officialNormalization() Normalization {
	return Normalization{
		MaxAmount:            10000,
		MaxInstallments:      12,
		AmountVsAvgRatio:     10,
		MaxMinutes:           1440,
		MaxKM:                1000,
		MaxTXCount24H:        20,
		MaxMerchantAvgAmount: 10000,
	}
}

func officialMCCRisk() map[string]float64 {
	return map[string]float64{
		"5411": 0.15,
		"5812": 0.30,
		"5912": 0.20,
		"5944": 0.45,
		"7801": 0.80,
		"7802": 0.75,
		"7995": 0.85,
		"4511": 0.35,
		"5311": 0.25,
		"5999": 0.50,
	}
}

func assertVectorClose(t *testing.T, got Vector, expected Vector) {
	t.Helper()

	const tolerance = 0.0002

	for index := range expected {
		delta := float64(got[index] - expected[index])
		if delta < 0 {
			delta = -delta
		}

		if delta > tolerance {
			t.Fatalf("dimension %d mismatch: got %s expected %s", index, formatVector(got), formatVector(expected))
		}
	}
}
