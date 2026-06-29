package fraudscore

import (
	"fmt"
	"slices"
	"time"
)

type Vectorizer struct {
	normalization Normalization
	mccRisk       map[string]float64
}

func NewVectorizer(normalization Normalization, mccRisk map[string]float64) (Vectorizer, error) {
	if err := normalization.Validate(); err != nil {
		return Vectorizer{}, err
	}

	return Vectorizer{
		normalization: normalization,
		mccRisk:       mccRisk,
	}, nil
}

func (v Vectorizer) Vectorize(request FraudScoreRequest) (Vector, error) {
	requestedAt, err := time.Parse(time.RFC3339, request.Transaction.RequestedAt)
	if err != nil {
		return Vector{}, &ValidationError{Message: "transaction.requested_at must be a valid RFC3339 timestamp"}
	}

	var vector Vector

	vector[0] = float32(clamp(request.Transaction.Amount / v.normalization.MaxAmount))
	vector[1] = float32(clamp(float64(request.Transaction.Installments) / v.normalization.MaxInstallments))
	vector[2] = float32(v.amountVsAverage(request.Transaction.Amount, request.Customer.AvgAmount))
	vector[3] = float32(float64(requestedAt.UTC().Hour()) / 23.0)
	vector[4] = float32(float64(weekdayIndex(requestedAt.UTC())) / 6.0)
	vector[5] = -1
	vector[6] = -1
	vector[7] = float32(clamp(request.Terminal.KMFromHome / v.normalization.MaxKM))
	vector[8] = float32(clamp(float64(request.Customer.TXCount24H) / v.normalization.MaxTXCount24H))
	vector[9] = boolToFloat32(request.Terminal.IsOnline)
	vector[10] = boolToFloat32(request.Terminal.CardPresent)
	vector[11] = boolToFloat32(!slices.Contains(request.Customer.KnownMerchants, request.Merchant.ID))
	vector[12] = float32(v.lookupMCCRisk(request.Merchant.MCC))
	vector[13] = float32(clamp(request.Merchant.AvgAmount / v.normalization.MaxMerchantAvgAmount))

	if request.LastTransaction == nil {
		return vector, nil
	}

	lastTimestamp, err := time.Parse(time.RFC3339, request.LastTransaction.Timestamp)
	if err != nil {
		return Vector{}, &ValidationError{Message: "last_transaction.timestamp must be a valid RFC3339 timestamp"}
	}

	minutesSinceLast := requestedAt.UTC().Sub(lastTimestamp.UTC()).Minutes()
	if minutesSinceLast < 0 {
		minutesSinceLast = 0
	}

	vector[5] = float32(clamp(minutesSinceLast / v.normalization.MaxMinutes))
	vector[6] = float32(clamp(request.LastTransaction.KMFromCurrent / v.normalization.MaxKM))

	return vector, nil
}

func (v Vectorizer) amountVsAverage(amount float64, customerAverage float64) float64 {
	if customerAverage <= 0 {
		if amount <= 0 {
			return 0
		}

		return 1
	}

	return clamp((amount / customerAverage) / v.normalization.AmountVsAvgRatio)
}

func (v Vectorizer) lookupMCCRisk(mcc string) float64 {
	if value, ok := v.mccRisk[mcc]; ok {
		return value
	}

	return DefaultMCCRisk
}

func clamp(value float64) float64 {
	switch {
	case value < 0:
		return 0
	case value > 1:
		return 1
	default:
		return value
	}
}

func weekdayIndex(timestamp time.Time) int {
	return (int(timestamp.Weekday()) + 6) % 7
}

func boolToFloat32(value bool) float32 {
	if value {
		return 1
	}

	return 0
}

func formatVector(vector Vector) string {
	return fmt.Sprintf("%v", vector)
}
