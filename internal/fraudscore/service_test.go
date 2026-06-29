package fraudscore

import "testing"

func TestScoreUsesFixedCompetitionThreshold(t *testing.T) {
	t.Parallel()

	vectorizer, err := NewVectorizer(officialNormalization(), officialMCCRisk())
	if err != nil {
		t.Fatalf("new vectorizer: %v", err)
	}

	service := NewService(vectorizer, stubSearcher{
		neighbors: []Neighbor{
			{Label: LabelFraud},
			{Label: LabelFraud},
			{Label: LabelFraud},
			{Label: LabelLegit},
			{Label: LabelLegit},
		},
	})

	response, err := service.Score(FraudScoreRequest{
		Transaction: Transaction{RequestedAt: "2026-03-11T18:45:53Z"},
	})
	if err != nil {
		t.Fatalf("score request: %v", err)
	}

	if response.Approved {
		t.Fatal("expected score 0.6 to be denied")
	}

	if response.FraudScore != 0.6 {
		t.Fatalf("expected fraud score 0.6, got %.2f", response.FraudScore)
	}
}

func TestScoreMatchesStudyFixtureExpectations(t *testing.T) {
	t.Parallel()

	runtime, err := LoadRuntime(studyResourcePaths())
	if err != nil {
		t.Fatalf("load runtime: %v", err)
	}

	testCases := []struct {
		name       string
		request    FraudScoreRequest
		approved   bool
		fraudScore float64
	}{
		{
			name: "official legit example",
			request: FraudScoreRequest{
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
			},
			approved:   true,
			fraudScore: 0,
		},
		{
			name: "official fraud example",
			request: FraudScoreRequest{
				ID: "tx-1788243118",
				Transaction: Transaction{
					Amount:       4368.82,
					Installments: 8,
					RequestedAt:  "2026-03-17T02:04:06Z",
				},
				Customer: Customer{
					AvgAmount:      68.88,
					TXCount24H:     18,
					KnownMerchants: []string{"MERC-004", "MERC-004", "MERC-015", "MERC-017", "MERC-007"},
				},
				Merchant: Merchant{
					ID:        "MERC-062",
					MCC:       "7801",
					AvgAmount: 25.55,
				},
				Terminal: Terminal{
					IsOnline:    true,
					CardPresent: false,
					KMFromHome:  881.6139684714,
				},
				LastTransaction: &LastTransaction{
					Timestamp:     "2026-03-17T01:58:06Z",
					KMFromCurrent: 660.9200962961,
				},
			},
			approved:   false,
			fraudScore: 1,
		},
	}

	for _, testCase := range testCases {
		testCase := testCase
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			response, err := runtime.Service.Score(testCase.request)
			if err != nil {
				t.Fatalf("score request: %v", err)
			}

			if response.Approved != testCase.approved {
				t.Fatalf("expected approved=%t, got %t", testCase.approved, response.Approved)
			}

			if response.FraudScore != testCase.fraudScore {
				t.Fatalf("expected fraud score %.1f, got %.1f", testCase.fraudScore, response.FraudScore)
			}
		})
	}
}

type stubSearcher struct {
	neighbors []Neighbor
}

func (s stubSearcher) Search(_ Vector, _ int) ([]Neighbor, error) {
	return s.neighbors, nil
}
