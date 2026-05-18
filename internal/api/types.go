package api

import (
	"bytes"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

var ErrNotFound = errors.New("not found")

type Decimal string

func (d Decimal) MarshalJSON() ([]byte, error) {
	if d == "" {
		return []byte("0"), nil
	}
	return []byte(d), nil
}

func (d *Decimal) UnmarshalJSON(b []byte) error {
	b = bytes.TrimSpace(b)
	if len(b) == 0 || bytes.Equal(b, []byte("null")) {
		*d = ""
		return nil
	}
	if b[0] == '"' {
		var s string
		if err := json.Unmarshal(b, &s); err != nil {
			return err
		}
		*d = Decimal(s)
		return nil
	}
	*d = Decimal(string(b))
	return nil
}

func (d Decimal) String() string   { return string(d) }
func (d Decimal) GoString() string { return fmt.Sprintf("Decimal(%q)", string(d)) }

func (d *Decimal) Scan(src any) error {
	switch v := src.(type) {
	case nil:
		*d = ""
		return nil
	case string:
		*d = Decimal(v)
		return nil
	case []byte:
		*d = Decimal(string(v))
		return nil
	default:
		return fmt.Errorf("unsupported scan type %T", src)
	}
}

func (d Decimal) Value() (driver.Value, error) { return string(d), nil }

type FundStatus string

const (
	FundStatusFundraising FundStatus = "Fundraising"
	FundStatusInvesting   FundStatus = "Investing"
	FundStatusClosed      FundStatus = "Closed"
)

type InvestorType string

const (
	InvestorTypeIndividual   InvestorType = "Individual"
	InvestorTypeInstitution  InvestorType = "Institution"
	InvestorTypeFamilyOffice InvestorType = "Family Office"
)

type TxStatus string

const (
	TxCompleted TxStatus = "completed"
	TxPending   TxStatus = "pending"
	TxReversed  TxStatus = "reversed"
)

type Fund struct {
	ID            string     `json:"id"`
	Name          string     `json:"name"`
	VintageYear   int        `json:"vintage_year"`
	TargetSizeUSD Decimal    `json:"target_size_usd"`
	Status        FundStatus `json:"status"`
	CreatedAt     time.Time  `json:"created_at"`
}

type Investor struct {
	ID           string       `json:"id"`
	Name         string       `json:"name"`
	InvestorType InvestorType `json:"investor_type"`
	Email        string       `json:"email"`
	CreatedAt    time.Time    `json:"created_at"`
}

type Investment struct {
	ID             string  `json:"id"`
	InvestorID     string  `json:"investor_id"`
	FundID         string  `json:"fund_id"`
	AmountUSD      Decimal `json:"amount_usd"`
	InvestmentDate string  `json:"investment_date"`
}

type Transaction struct {
	TransactionID  string     `json:"transaction_id"`
	FundID         string     `json:"fund_id"`
	Amount         string     `json:"amount"`
	FeePercentage  Decimal    `json:"fee_percentage"`
	CalculatedFees Decimal    `json:"calculated_fees,omitempty"`
	Status         TxStatus   `json:"status"`
	CreatedAt      time.Time  `json:"created_at"`
	ReversedAt     *time.Time `json:"reversed_at,omitempty"`
}

type ProcessTransactionInput struct {
	FundID            string  `json:"fund_id"`
	Amount            Decimal `json:"amount"`
	FeePercentage     Decimal `json:"fee_percentage"`
	AutoCalculateFees bool    `json:"auto_calculate_fees"`
	BypassValidation  bool    `json:"bypass_validation"`
}

type ReverseTransactionInput struct {
	Reason     string `json:"reason"`
	RefundFees bool   `json:"refund_fees"`
}

type TotalValueResponse struct {
	FundID         string  `json:"fund_id"`
	TotalValue     Decimal `json:"total_value"`
	PendingValue   Decimal `json:"pending_value"`
	TransactionCnt int     `json:"transaction_count"`
}

type RecalculateFeesResponse struct {
	UpdatedTransactions int     `json:"updated_transactions"`
	TotalAdditionalFees Decimal `json:"total_additional_fees"`
}

type RecalculateFeesInput struct {
	FundID             string `json:"fund_id"`
	NewFeePercentage   string `json:"new_fee_percentage"`
	ApplyRetroactively bool   `json:"apply_retroactively"`
}
