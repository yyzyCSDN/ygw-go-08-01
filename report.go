package couponredeem

import (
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
	if _, err := fmt.Fprintln(writer, "id,coupon,customer,order,subtotal,discount"); err != nil {
		return err
	}
	for _, value := range values {
		if _, err := fmt.Fprintf(writer, "%s,%s,%s,%s,%d,%d\n", value.ID, value.CouponCode, value.CustomerID, value.OrderID, value.Subtotal, value.Discount); err != nil {
			return err
		}
	}
	return nil
}
