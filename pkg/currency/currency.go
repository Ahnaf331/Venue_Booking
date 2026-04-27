package currency

import "fmt"

// Code represents a 3-letter ISO currency code.
type Code string

const (
	BDT Code = "BDT"
	USD Code = "USD"
)

// Money pairs an amount with its currency — always use this instead of a bare float64.
type Money struct {
	Amount   float64
	Currency Code
}

func NewMoney(amount float64, currency Code) Money {
	return Money{Amount: amount, Currency: currency}
}

func (m Money) String() string {
	switch m.Currency {
	case BDT:
		return fmt.Sprintf("৳%.2f", m.Amount)
	case USD:
		return fmt.Sprintf("$%.2f", m.Amount)
	default:
		return fmt.Sprintf("%.2f %s", m.Amount, m.Currency)
	}
}

// Converter converts between BDT and USD using a fixed exchange rate.
type Converter struct {
	bdtPerUSD float64
}

func NewConverter(usdToBDTRate float64) *Converter {
	return &Converter{bdtPerUSD: usdToBDTRate}
}

func (c *Converter) ToUSD(bdt Money) Money {
	return Money{Amount: bdt.Amount / c.bdtPerUSD, Currency: USD}
}

func (c *Converter) ToBDT(usd Money) Money {
	return Money{Amount: usd.Amount * c.bdtPerUSD, Currency: BDT}
}
