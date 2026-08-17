package couponredeem

import (
	"encoding/csv"
	"fmt"
	"io"
)

type Reconciliation struct {
	Count         int
	SubtotalTotal int64
	DiscountTotal int64
}

func Summarize(values []Redemption) Reconciliation {
	var result Reconciliation
	for _, value := range values {
		result.Count++
		result.SubtotalTotal += value.Subtotal
		result.DiscountTotal += value.Discount
	}
	return result
}

func ExportCSV(writer io.Writer, values []Redemption) error {
	csvWriter := csv.NewWriter(writer)
	if err := csvWriter.Write([]string{"id", "coupon", "customer", "order", "subtotal", "discount"}); err != nil {
		return err
	}
	for _, value := range values {
		if err := csvWriter.Write([]string{
			value.ID,
			value.CouponCode,
			value.CustomerID,
			value.OrderID,
			fmt.Sprintf("%d", value.Subtotal),
			fmt.Sprintf("%d", value.Discount),
		}); err != nil {
			return err
		}
	}
	csvWriter.Flush()
	return csvWriter.Error()
}
