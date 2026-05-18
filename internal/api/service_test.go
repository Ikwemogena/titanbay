package api

import (
	"context"
	"errors"
	"testing"
)

type fakeRepo struct {
	listTransactionsByFund    []Transaction
	listTransactionsErr       error
	updateFeesCalls           int
	updateFeesCount           int
	updateFeesErr             error
	updateFeesID              string
	updateFeesFee             string
	updateFeesApply           bool
	updateFeesCalledWithID    string
	updateFeesCalledWithFee   string
	updateFeesCalledWithApply bool
}

func (f *fakeRepo) ListFunds(context.Context) ([]Fund, error)         { return nil, nil }
func (f *fakeRepo) CreateFund(context.Context, Fund) (Fund, error)    { return Fund{}, nil }
func (f *fakeRepo) UpdateFund(context.Context, Fund) (Fund, error)    { return Fund{}, nil }
func (f *fakeRepo) GetFund(context.Context, string) (Fund, error)     { return Fund{}, nil }
func (f *fakeRepo) ListInvestors(context.Context) ([]Investor, error) { return nil, nil }
func (f *fakeRepo) CreateInvestor(context.Context, Investor) (Investor, error) {
	return Investor{}, nil
}
func (f *fakeRepo) ListFundInvestments(context.Context, string) ([]Investment, error) {
	return nil, nil
}
func (f *fakeRepo) CreateInvestment(context.Context, string, Investment) (Investment, error) {
	return Investment{}, nil
}
func (f *fakeRepo) ListTransactions(context.Context) ([]Transaction, error) { return nil, nil }
func (f *fakeRepo) ListTransactionsByFund(context.Context, string) ([]Transaction, error) {
	return f.listTransactionsByFund, f.listTransactionsErr
}
func (f *fakeRepo) ProcessTransaction(context.Context, ProcessTransactionInput) (Transaction, error) {
	return Transaction{}, nil
}
func (f *fakeRepo) ReverseTransaction(context.Context, string, ReverseTransactionInput) (Transaction, error) {
	return Transaction{}, nil
}
func (f *fakeRepo) UpdateFees(_ context.Context, id, fee string, apply bool) (int, error) {
	f.updateFeesCalls++
	f.updateFeesCalledWithID = id
	f.updateFeesCalledWithFee = fee
	f.updateFeesCalledWithApply = apply
	return f.updateFeesCount, f.updateFeesErr
}

func TestServiceFundTotalValue(t *testing.T) {
	cases := []struct {
		name        string
		txs         []Transaction
		include     bool
		wantTotal   Decimal
		wantPending Decimal
		wantCount   int
	}{
		{
			name: "mixed statuses",
			txs: []Transaction{
				{FundID: "fund-1", Amount: "100.00", Status: TxCompleted},
				{FundID: "fund-1", Amount: "25.50", Status: TxPending},
				{FundID: "fund-1", Amount: "14.50", Status: TxCompleted},
			},
			include:     false,
			wantTotal:   Decimal("114.50"),
			wantPending: Decimal("25.50"),
			wantCount:   3,
		},
		{
			name: "pending only",
			txs: []Transaction{
				{FundID: "fund-1", Amount: "25.50", Status: TxPending},
			},
			include:     true,
			wantTotal:   Decimal("25.50"),
			wantPending: Decimal("25.50"),
			wantCount:   1,
		},
		{
			name: "completed only",
			txs: []Transaction{
				{FundID: "fund-1", Amount: "80.25", Status: TxCompleted},
			},
			include:     false,
			wantTotal:   Decimal("80.25"),
			wantPending: Decimal(""),
			wantCount:   1,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			repo := &fakeRepo{listTransactionsByFund: tc.txs}
			svc := NewService(repo)
			out, err := svc.FundTotalValue(context.Background(), "fund-1", tc.include)
			if err != nil {
				t.Fatal(err)
			}
			if out.TotalValue != tc.wantTotal {
				t.Fatalf("expected %s, got %s", tc.wantTotal, out.TotalValue)
			}
			if out.PendingValue != tc.wantPending {
				t.Fatalf("expected pending %s, got %s", tc.wantPending, out.PendingValue)
			}
			if out.TransactionCnt != tc.wantCount {
				t.Fatalf("expected count %d, got %d", tc.wantCount, out.TransactionCnt)
			}
		})
	}
}

func TestServiceRecalculateFees(t *testing.T) {
	cases := []struct {
		name        string
		apply       bool
		txs         []Transaction
		wantDelta   Decimal
		wantUpdated int
	}{
		{
			name:  "pending only when apply is false",
			apply: false,
			txs: []Transaction{
				{FundID: "fund-1", Amount: "100.00", FeePercentage: Decimal("2.00"), Status: TxCompleted},
				{FundID: "fund-1", Amount: "50.00", FeePercentage: Decimal("1.00"), Status: TxPending},
				{FundID: "fund-1", Amount: "25.00", FeePercentage: Decimal("1.00"), Status: TxReversed},
			},
			wantDelta:   Decimal("1.00"),
			wantUpdated: 2,
		},
		{
			name:  "completed and pending when apply is true",
			apply: true,
			txs: []Transaction{
				{FundID: "fund-1", Amount: "100.00", FeePercentage: Decimal("2.00"), Status: TxCompleted},
				{FundID: "fund-1", Amount: "50.00", FeePercentage: Decimal("1.00"), Status: TxPending},
				{FundID: "fund-1", Amount: "25.00", FeePercentage: Decimal("1.00"), Status: TxReversed},
			},
			wantDelta:   Decimal("2.00"),
			wantUpdated: 2,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			repo := &fakeRepo{
				listTransactionsByFund: tc.txs,
				updateFeesCount:        tc.wantUpdated,
			}
			svc := NewService(repo)

			out, err := svc.RecalculateFees(context.Background(), "fund-1", "3.00", tc.apply)
			if err != nil {
				t.Fatal(err)
			}
			if out.UpdatedTransactions != tc.wantUpdated {
				t.Fatalf("expected %d updated transactions, got %d", tc.wantUpdated, out.UpdatedTransactions)
			}
			if out.TotalAdditionalFees != tc.wantDelta {
				t.Fatalf("expected additional fees %s, got %s", tc.wantDelta, out.TotalAdditionalFees)
			}
			if repo.updateFeesCalls != 1 {
				t.Fatalf("expected update fees to be called once, got %d", repo.updateFeesCalls)
			}
			if repo.updateFeesCalledWithID != "fund-1" {
				t.Fatalf("expected update fees id fund-1, got %s", repo.updateFeesCalledWithID)
			}
			if repo.updateFeesCalledWithFee != "3.00" {
				t.Fatalf("expected update fees fee 3.00, got %s", repo.updateFeesCalledWithFee)
			}
			if repo.updateFeesCalledWithApply != tc.apply {
				t.Fatalf("expected update fees apply=%v, got %v", tc.apply, repo.updateFeesCalledWithApply)
			}
		})
	}
}

func TestServicePropagatesRepoErrors(t *testing.T) {
	cases := []struct {
		name string
		repo *fakeRepo
		call func(*Service) error
	}{
		{
			name: "fund total value",
			repo: &fakeRepo{listTransactionsErr: errors.New("db down")},
			call: func(s *Service) error {
				_, err := s.FundTotalValue(context.Background(), "fund-1", false)
				return err
			},
		},
		{
			name: "recalculate fees",
			repo: &fakeRepo{listTransactionsErr: errors.New("db down")},
			call: func(s *Service) error {
				_, err := s.RecalculateFees(context.Background(), "fund-1", "3.00", false)
				return err
			},
		},
		{
			name: "update fees error",
			repo: &fakeRepo{listTransactionsByFund: []Transaction{{FundID: "fund-1", Amount: "10.00", FeePercentage: Decimal("1.00"), Status: TxCompleted}}, updateFeesErr: errors.New("update failed")},
			call: func(s *Service) error {
				_, err := s.RecalculateFees(context.Background(), "fund-1", "3.00", false)
				return err
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			svc := NewService(tc.repo)
			if err := tc.call(svc); err == nil {
				t.Fatal("expected error")
			}
		})
	}
}
