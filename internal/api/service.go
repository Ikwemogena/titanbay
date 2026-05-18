package api

import (
	"context"
	"fmt"
	"strconv"
)

type Repository interface {
	ListFunds(context.Context) ([]Fund, error)
	CreateFund(context.Context, Fund) (Fund, error)
	UpdateFund(context.Context, Fund) (Fund, error)
	GetFund(context.Context, string) (Fund, error)
	ListInvestors(context.Context) ([]Investor, error)
	CreateInvestor(context.Context, Investor) (Investor, error)
	ListFundInvestments(context.Context, string) ([]Investment, error)
	CreateInvestment(context.Context, string, Investment) (Investment, error)
	ListTransactions(context.Context) ([]Transaction, error)
	ListTransactionsByFund(context.Context, string) ([]Transaction, error)
	ProcessTransaction(context.Context, ProcessTransactionInput) (Transaction, error)
	ReverseTransaction(context.Context, string, ReverseTransactionInput) (Transaction, error)
	UpdateFees(context.Context, string, string, bool) (int, error)
}

type Service struct{ repo Repository }

func NewService(repo Repository) *Service { return &Service{repo: repo} }

func (s *Service) ListFunds(ctx context.Context) ([]Fund, error) { return s.repo.ListFunds(ctx) }
func (s *Service) CreateFund(ctx context.Context, in Fund) (Fund, error) {
	return s.repo.CreateFund(ctx, in)
}
func (s *Service) UpdateFund(ctx context.Context, in Fund) (Fund, error) {
	return s.repo.UpdateFund(ctx, in)
}
func (s *Service) GetFund(ctx context.Context, id string) (Fund, error) {
	return s.repo.GetFund(ctx, id)
}
func (s *Service) ListInvestors(ctx context.Context) ([]Investor, error) {
	return s.repo.ListInvestors(ctx)
}
func (s *Service) CreateInvestor(ctx context.Context, in Investor) (Investor, error) {
	return s.repo.CreateInvestor(ctx, in)
}
func (s *Service) ListFundInvestments(ctx context.Context, id string) ([]Investment, error) {
	return s.repo.ListFundInvestments(ctx, id)
}
func (s *Service) CreateInvestment(ctx context.Context, fundID string, in Investment) (Investment, error) {
	return s.repo.CreateInvestment(ctx, fundID, in)
}
func (s *Service) ListTransactions(ctx context.Context) ([]Transaction, error) {
	return s.repo.ListTransactions(ctx)
}
func (s *Service) ProcessTransaction(ctx context.Context, in ProcessTransactionInput) (Transaction, error) {
	return s.repo.ProcessTransaction(ctx, in)
}
func (s *Service) ReverseTransaction(ctx context.Context, id string, in ReverseTransactionInput) (Transaction, error) {
	return s.repo.ReverseTransaction(ctx, id, in)
}
func (s *Service) FundTotalValue(ctx context.Context, id string, includePending bool) (TotalValueResponse, error) {
	txs, err := s.repo.ListTransactionsByFund(ctx, id)
	if err != nil {
		return TotalValueResponse{}, err
	}
	var total, pending Decimal
	for _, tx := range txs {
		switch tx.Status {
		case TxCompleted:
			total = addDecimal(total, Decimal(tx.Amount))
		case TxPending:
			pending = addDecimal(pending, Decimal(tx.Amount))
		}
	}
	if includePending {
		total = addDecimal(total, pending)
	}
	return TotalValueResponse{FundID: id, TotalValue: total, PendingValue: pending, TransactionCnt: len(txs)}, nil
}
func (s *Service) RecalculateFees(ctx context.Context, id, fee string, apply bool) (RecalculateFeesResponse, error) {
	txs, err := s.repo.ListTransactionsByFund(ctx, id)
	if err != nil {
		return RecalculateFeesResponse{}, err
	}
	var totalAdditional Decimal
	for _, tx := range txs {
		if shouldRecalculateFee(tx.Status, apply) {
			newDelta := feeDelta(tx.Amount, fee, tx.FeePercentage.String())
			totalAdditional = addDecimal(totalAdditional, newDelta)
		}
	}
	updated, err := s.repo.UpdateFees(ctx, id, fee, apply)
	if err != nil {
		return RecalculateFeesResponse{}, err
	}
	return RecalculateFeesResponse{UpdatedTransactions: updated, TotalAdditionalFees: totalAdditional}, nil
}

func shouldRecalculateFee(status TxStatus, apply bool) bool {
	if apply {
		return status == TxCompleted || status == TxPending
	}
	return status == TxPending
}

func addDecimal(a, b Decimal) Decimal {
	if a == "" {
		a = "0"
	}
	if b == "" {
		b = "0"
	}
	// decimal strings are preserved for the API contract; the backing SQL uses numeric types.
	// This keeps the calculation explicit at the service layer.
	ai, _ := strconv.ParseFloat(a.String(), 64)
	bi, _ := strconv.ParseFloat(b.String(), 64)
	return Decimal(fmt.Sprintf("%.2f", ai+bi))
}

func feeDelta(amount, newFeePct, oldFeePct string) Decimal {
	amt, _ := strconv.ParseFloat(amount, 64)
	newPct, _ := strconv.ParseFloat(newFeePct, 64)
	oldPctF, _ := strconv.ParseFloat(oldFeePct, 64)
	return Decimal(fmt.Sprintf("%.2f", amt*(newPct-oldPctF)/100))
}
