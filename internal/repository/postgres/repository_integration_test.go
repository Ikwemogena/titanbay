package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"testing"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"

	"github.com/Ikwemogena/titanbay/internal/api"
	"github.com/Ikwemogena/titanbay/internal/db"
)

func TestPostgresCriticalFlow(t *testing.T) {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		t.Skip("DATABASE_URL not set")
	}

	conn, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()

	if err := conn.Ping(); err != nil {
		t.Skipf("skipping integration test, database unavailable: %v", err)
	}

	if err := db.EnsureSchemaFromFile(context.Background(), conn, "../../../db/schema.sql"); err != nil {
		t.Fatal(err)
	}
	if err := db.EnsureSQLFromFile(context.Background(), conn, "../../../db/seed.sql"); err != nil {
		t.Fatal(err)
	}

	repo := New(conn)
	svc := api.NewService(repo)
	ctx := context.Background()

	funds, err := repo.ListFunds(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(funds) == 0 {
		t.Fatal("expected seeded funds")
	}

	fund, err := repo.CreateFund(ctx, api.Fund{
		Name:          "Integration Fund",
		VintageYear:   2026,
		TargetSizeUSD: api.Decimal("125000000.00"),
		Status:        api.FundStatusFundraising,
	})
	if err != nil {
		t.Fatal(err)
	}
	if fund.ID == "" || fund.Name != "Integration Fund" {
		t.Fatalf("unexpected fund response: %#v", fund)
	}

	updatedFund, err := repo.UpdateFund(ctx, api.Fund{
		ID:            fund.ID,
		Name:          "Integration Fund Updated",
		VintageYear:   2027,
		TargetSizeUSD: api.Decimal("130000000.00"),
		Status:        api.FundStatusInvesting,
	})
	if err != nil {
		t.Fatal(err)
	}
	if updatedFund.Name != "Integration Fund Updated" || updatedFund.Status != api.FundStatusInvesting {
		t.Fatalf("unexpected updated fund: %#v", updatedFund)
	}

	email := fmt.Sprintf("integration-%d@example.com", time.Now().UnixNano())
	investor, err := repo.CreateInvestor(ctx, api.Investor{
		Name:         "Integration Investor",
		InvestorType: api.InvestorTypeInstitution,
		Email:        email,
	})
	if err != nil {
		t.Fatal(err)
	}
	if investor.ID == "" || investor.Email != email {
		t.Fatalf("unexpected investor response: %#v", investor)
	}

	investment, err := repo.CreateInvestment(ctx, fund.ID, api.Investment{
		InvestorID:     investor.ID,
		AmountUSD:      api.Decimal("5000000.00"),
		InvestmentDate: "2026-01-15",
	})
	if err != nil {
		t.Fatal(err)
	}
	if investment.ID == "" || investment.FundID != fund.ID {
		t.Fatalf("unexpected investment response: %#v", investment)
	}

	tx, err := repo.ProcessTransaction(ctx, api.ProcessTransactionInput{
		FundID:            fund.ID,
		Amount:            api.Decimal("1000000.00"),
		FeePercentage:     api.Decimal("2.50"),
		AutoCalculateFees: true,
		BypassValidation:  false,
	})
	if err != nil {
		t.Fatal(err)
	}
	if tx.Status != api.TxCompleted {
		t.Fatalf("unexpected tx status: %s", tx.Status)
	}

	pendingTx, err := repo.ProcessTransaction(ctx, api.ProcessTransactionInput{
		FundID:            fund.ID,
		Amount:            api.Decimal("250000.00"),
		FeePercentage:     api.Decimal("2.50"),
		AutoCalculateFees: true,
		BypassValidation:  true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if pendingTx.Status != api.TxPending {
		t.Fatalf("unexpected pending tx status: %s", pendingTx.Status)
	}

	totalCompleted, err := svc.FundTotalValue(ctx, fund.ID, false)
	if err != nil {
		t.Fatal(err)
	}
	totalIncludingPending, err := svc.FundTotalValue(ctx, fund.ID, true)
	if err != nil {
		t.Fatal(err)
	}
	if totalCompleted.TotalValue == totalIncludingPending.TotalValue {
		t.Fatal("expected include_pending=true to change total_value")
	}
	if totalCompleted.PendingValue == "" {
		t.Fatal("expected pending subtotal")
	}

	reversed, err := repo.ReverseTransaction(ctx, tx.TransactionID, api.ReverseTransactionInput{})
	if err != nil {
		t.Fatal(err)
	}
	if reversed.Status != api.TxReversed {
		t.Fatalf("expected reversed, got %s", reversed.Status)
	}
	if reversed.CalculatedFees != api.Decimal("25000.00") {
		t.Fatalf("expected calculated fees to remain on non-refund reverse, got %s", reversed.CalculatedFees)
	}

	refundTx, err := repo.ProcessTransaction(ctx, api.ProcessTransactionInput{
		FundID:            fund.ID,
		Amount:            api.Decimal("500000.00"),
		FeePercentage:     api.Decimal("2.50"),
		AutoCalculateFees: true,
		BypassValidation:  false,
	})
	if err != nil {
		t.Fatal(err)
	}
	refunded, err := repo.ReverseTransaction(ctx, refundTx.TransactionID, api.ReverseTransactionInput{Reason: "refund requested", RefundFees: true})
	if err != nil {
		t.Fatal(err)
	}
	if refunded.CalculatedFees != api.Decimal("0.00") {
		t.Fatalf("expected refunded fees to be zeroed, got %s", refunded.CalculatedFees)
	}

	if _, err := repo.GetFund(ctx, "00000000-0000-0000-0000-000000000000"); err == nil {
		t.Fatal("expected not found for missing fund")
	}

	if _, err := repo.ListFundInvestments(ctx, fund.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.ListFundInvestments(ctx, "00000000-0000-0000-0000-000000000000"); err == nil {
		t.Fatal("expected not found for missing fund investments")
	}
	if _, err := repo.CreateInvestment(ctx, "00000000-0000-0000-0000-000000000000", api.Investment{
		InvestorID:     investor.ID,
		AmountUSD:      api.Decimal("1000000.00"),
		InvestmentDate: "2026-07-01",
	}); !errors.Is(err, api.ErrNotFound) {
		t.Fatal("expected not found for missing fund investment create")
	}
	if _, err := repo.CreateInvestment(ctx, fund.ID, api.Investment{
		InvestorID:     "00000000-0000-0000-0000-000000000000",
		AmountUSD:      api.Decimal("1000000.00"),
		InvestmentDate: "2026-07-01",
	}); !errors.Is(err, api.ErrNotFound) {
		t.Fatal("expected not found for missing investor investment create")
	}
}
