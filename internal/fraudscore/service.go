package fraudscore

import "fmt"

type Service struct {
	vectorizer Vectorizer
	searcher   Searcher
}

func NewService(vectorizer Vectorizer, searcher Searcher) Service {
	return Service{
		vectorizer: vectorizer,
		searcher:   searcher,
	}
}

func (s Service) Score(request FraudScoreRequest) (FraudScoreResponse, error) {
	vector, err := s.vectorizer.Vectorize(request)
	if err != nil {
		return FraudScoreResponse{}, err
	}

	neighbors, err := s.searcher.Search(vector, NeighborCount)
	if err != nil {
		return FraudScoreResponse{}, fmt.Errorf("search nearest neighbors: %w", err)
	}

	if len(neighbors) == 0 {
		return FraudScoreResponse{}, fmt.Errorf("search nearest neighbors: empty result set")
	}

	fraudCount := 0
	for _, neighbor := range neighbors {
		if neighbor.Label == LabelFraud {
			fraudCount++
		}
	}

	fraudScore := float64(fraudCount) / float64(len(neighbors))

	return FraudScoreResponse{
		Approved:   fraudScore < ApprovalThreshold,
		FraudScore: fraudScore,
	}, nil
}
