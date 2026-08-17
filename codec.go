package couponredeem

import (
	"encoding/json"
	"fmt"
)

func EncodeLedger(values []Redemption) ([]byte, error) {
	copyValues := make([]Redemption, len(values))
	for index, value := range values {
		copyValues[index] = cloneRedemption(value)
	}
	data, err := json.Marshal(copyValues)
	if err != nil {
		return nil, fmt.Errorf("encode redemption ledger: %w", err)
	}
	return data, nil
}

func DecodeLedger(data []byte) ([]Redemption, error) {
	var values []Redemption
	if err := json.Unmarshal(data, &values); err != nil {
		return nil, fmt.Errorf("decode redemption ledger: %w", err)
	}
	for index, value := range values {
		values[index] = cloneRedemption(value)
	}
	return values, nil
}
