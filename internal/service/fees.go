// This file caters calculation logic of stocky of stock purchasing.
package service

import "github.com/shopspring/decimal"

type PurchaseCost struct {
	StockCost   decimal.Decimal
	Brokerage   decimal.Decimal
	STT         decimal.Decimal
	GST         decimal.Decimal
	ExchangeFee decimal.Decimal
	SEBIFee     decimal.Decimal
	StampDuty   decimal.Decimal
	Total       decimal.Decimal
}

// Calculates the stock purchase cost (quantity × price) and additional charges like brokerage,
// STT, GST and regulatory fees using assumed rates.
// Returns an expense breakdown and
// total company expenditure for recording debit and credit entries in the ledger.
// Brokerage: 0.1%, STT	0.1%, Exchange fee	0.003%, SEBI fee	0.0001%, Stamp duty	0.015%, GST	18%
func CalculatePurchaseCost(quantity decimal.Decimal, price decimal.Decimal) PurchaseCost {

	stockCost := quantity.Mul(price).Round(4)

	brokerage := stockCost.Mul(decimal.NewFromFloat(0.001)).Round(4)
	stt := stockCost.Mul(decimal.NewFromFloat(0.001)).Round(4)
	exchangeFee := stockCost.Mul(decimal.NewFromFloat(0.00003)).Round(4)
	sebiFee := stockCost.Mul(decimal.NewFromFloat(0.000001)).Round(4)
	stampDuty := stockCost.Mul(decimal.NewFromFloat(0.00015)).Round(4)

	gst := brokerage.
		Add(exchangeFee).
		Add(sebiFee).
		Mul(decimal.NewFromFloat(0.18)).
		Round(4)

	total := stockCost.
		Add(brokerage).
		Add(stt).
		Add(exchangeFee).
		Add(sebiFee).
		Add(stampDuty).
		Add(gst)

	return PurchaseCost{
		StockCost:   stockCost,
		Brokerage:   brokerage,
		STT:         stt,
		GST:         gst,
		ExchangeFee: exchangeFee,
		SEBIFee:     sebiFee,
		StampDuty:   stampDuty,
		Total:       total,
	}
}
