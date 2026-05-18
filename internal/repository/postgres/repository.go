package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"

	"github.com/Ikwemogena/titanbay/internal/api"
)

type Repository struct{ db *sql.DB }

func New(db *sql.DB) *Repository { return &Repository{db: db} }

func (r *Repository) ListFunds(ctx context.Context) ([]api.Fund, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, name, vintage_year, target_size_usd::text, status, created_at FROM funds ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]api.Fund, 0)
	for rows.Next() {
		var f api.Fund
		if err := rows.Scan(&f.ID, &f.Name, &f.VintageYear, &f.TargetSizeUSD, &f.Status, &f.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	return out, rows.Err()
}

func (r *Repository) CreateFund(ctx context.Context, in api.Fund) (api.Fund, error) {
	var out api.Fund
	err := r.db.QueryRowContext(ctx, `INSERT INTO funds (name, vintage_year, target_size_usd, status) VALUES ($1,$2,$3,$4) RETURNING id, name, vintage_year, target_size_usd::text, status, created_at`,
		in.Name, in.VintageYear, in.TargetSizeUSD.String(), in.Status).Scan(&out.ID, &out.Name, &out.VintageYear, &out.TargetSizeUSD, &out.Status, &out.CreatedAt)
	return out, err
}

func (r *Repository) UpdateFund(ctx context.Context, in api.Fund) (api.Fund, error) {
	var out api.Fund
	err := r.db.QueryRowContext(ctx, `UPDATE funds SET name=$2, vintage_year=$3, target_size_usd=$4, status=$5 WHERE id=$1 RETURNING id, name, vintage_year, target_size_usd::text, status, created_at`,
		in.ID, in.Name, in.VintageYear, in.TargetSizeUSD.String(), in.Status).Scan(&out.ID, &out.Name, &out.VintageYear, &out.TargetSizeUSD, &out.Status, &out.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return api.Fund{}, api.ErrNotFound
	}
	return out, err
}

func (r *Repository) GetFund(ctx context.Context, id string) (api.Fund, error) {
	var f api.Fund
	err := r.db.QueryRowContext(ctx, `SELECT id, name, vintage_year, target_size_usd::text, status, created_at FROM funds WHERE id=$1`, id).
		Scan(&f.ID, &f.Name, &f.VintageYear, &f.TargetSizeUSD, &f.Status, &f.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return api.Fund{}, api.ErrNotFound
	}
	return f, err
}

func (r *Repository) ListInvestors(ctx context.Context) ([]api.Investor, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, name, investor_type, email, created_at FROM investors ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]api.Investor, 0)
	for rows.Next() {
		var i api.Investor
		if err := rows.Scan(&i.ID, &i.Name, &i.InvestorType, &i.Email, &i.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, i)
	}
	return out, rows.Err()
}

func (r *Repository) CreateInvestor(ctx context.Context, in api.Investor) (api.Investor, error) {
	var out api.Investor
	err := r.db.QueryRowContext(ctx, `INSERT INTO investors (name, investor_type, email) VALUES ($1,$2,$3) RETURNING id, name, investor_type, email, created_at`,
		in.Name, in.InvestorType, in.Email).Scan(&out.ID, &out.Name, &out.InvestorType, &out.Email, &out.CreatedAt)
	return out, err
}

func (r *Repository) ListFundInvestments(ctx context.Context, fundID string) ([]api.Investment, error) {
	if err := r.db.QueryRowContext(ctx, `SELECT 1 FROM funds WHERE id=$1`, fundID).Scan(new(int)); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, api.ErrNotFound
		}
		return nil, err
	}
	rows, err := r.db.QueryContext(ctx, `SELECT id, investor_id, fund_id, amount_usd::text, investment_date FROM investments WHERE fund_id=$1 ORDER BY investment_date DESC`, fundID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]api.Investment, 0)
	for rows.Next() {
		var i api.Investment
		if err := rows.Scan(&i.ID, &i.InvestorID, &i.FundID, &i.AmountUSD, &i.InvestmentDate); err != nil {
			return nil, err
		}
		out = append(out, i)
	}
	return out, rows.Err()
}

func (r *Repository) CreateInvestment(ctx context.Context, fundID string, in api.Investment) (api.Investment, error) {
	if err := r.ensureFundExists(ctx, fundID); err != nil {
		return api.Investment{}, err
	}
	if err := r.ensureInvestorExists(ctx, in.InvestorID); err != nil {
		return api.Investment{}, err
	}
	var out api.Investment
	err := r.db.QueryRowContext(ctx, `INSERT INTO investments (investor_id, fund_id, amount_usd, investment_date) VALUES ($1,$2,$3,$4) RETURNING id, investor_id, fund_id, amount_usd::text, investment_date`,
		in.InvestorID, fundID, in.AmountUSD.String(), in.InvestmentDate).Scan(&out.ID, &out.InvestorID, &out.FundID, &out.AmountUSD, &out.InvestmentDate)
	return out, err
}

func (r *Repository) ensureFundExists(ctx context.Context, fundID string) error {
	if err := r.db.QueryRowContext(ctx, `SELECT 1 FROM funds WHERE id=$1`, fundID).Scan(new(int)); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return api.ErrNotFound
		}
		return err
	}
	return nil
}

func (r *Repository) ensureInvestorExists(ctx context.Context, investorID string) error {
	if err := r.db.QueryRowContext(ctx, `SELECT 1 FROM investors WHERE id=$1`, investorID).Scan(new(int)); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return api.ErrNotFound
		}
		return err
	}
	return nil
}

func (r *Repository) ListTransactions(ctx context.Context) ([]api.Transaction, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT transaction_id, fund_id, amount::text, fee_percentage::text, status, created_at FROM transactions ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]api.Transaction, 0)
	for rows.Next() {
		var t api.Transaction
		if err := rows.Scan(&t.TransactionID, &t.FundID, &t.Amount, &t.FeePercentage, &t.Status, &t.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

func (r *Repository) ListTransactionsByFund(ctx context.Context, fundID string) ([]api.Transaction, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT transaction_id, fund_id, amount::text, fee_percentage::text, status, created_at FROM transactions WHERE fund_id=$1 ORDER BY created_at DESC`, fundID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]api.Transaction, 0)
	for rows.Next() {
		var t api.Transaction
		if err := rows.Scan(&t.TransactionID, &t.FundID, &t.Amount, &t.FeePercentage, &t.Status, &t.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

func (r *Repository) ProcessTransaction(ctx context.Context, in api.ProcessTransactionInput) (api.Transaction, error) {
	amt, err := strconv.ParseFloat(in.Amount.String(), 64)
	if err != nil {
		return api.Transaction{}, err
	}
	feePct, err := strconv.ParseFloat(in.FeePercentage.String(), 64)
	if err != nil {
		return api.Transaction{}, err
	}
	fees := api.Decimal("0")
	if in.AutoCalculateFees {
		fees = api.Decimal(fmt.Sprintf("%.2f", amt*feePct/100))
	}
	status := api.TxCompleted
	if in.BypassValidation {
		status = api.TxPending
	}
	var out api.Transaction
	err = r.db.QueryRowContext(ctx, `INSERT INTO transactions (fund_id, amount, fee_percentage, calculated_fees, status) VALUES ($1,$2,$3,$4,$5) RETURNING transaction_id, fund_id, amount::text, fee_percentage::text, calculated_fees::text, status, created_at`,
		in.FundID, in.Amount.String(), in.FeePercentage.String(), fees.String(), status).Scan(&out.TransactionID, &out.FundID, &out.Amount, &out.FeePercentage, &out.CalculatedFees, &out.Status, &out.CreatedAt)
	return out, err
}

func (r *Repository) ReverseTransaction(ctx context.Context, id string, in api.ReverseTransactionInput) (api.Transaction, error) {
	var status string
	var calculatedFees sql.NullString
	var reversedAt sql.NullTime
	query := `UPDATE transactions SET status='reversed', reversed_at=now()`
	if in.RefundFees {
		query += `, calculated_fees=0`
	}
	query += ` WHERE transaction_id=$1 AND status='completed' RETURNING status, reversed_at, calculated_fees::text`
	err := r.db.QueryRowContext(ctx, query, id).Scan(&status, &reversedAt, &calculatedFees)
	if errors.Is(err, sql.ErrNoRows) {
		return api.Transaction{}, api.ErrNotFound
	}
	if err != nil {
		return api.Transaction{}, err
	}
	out := api.Transaction{TransactionID: id, Status: api.TxStatus(status)}
	if calculatedFees.Valid {
		out.CalculatedFees = api.Decimal(calculatedFees.String)
	}
	if reversedAt.Valid {
		out.ReversedAt = &reversedAt.Time
	}
	return out, nil
}

func (r *Repository) UpdateFees(ctx context.Context, fundID string, newFeePct string, applyRetro bool) (int, error) {
	var q string
	if applyRetro {
		q = `UPDATE transactions SET fee_percentage=$2, calculated_fees=(amount * $2 / 100.0) WHERE fund_id=$1 AND status IN ('completed','pending')`
	} else {
		q = `UPDATE transactions SET fee_percentage=$2, calculated_fees=(amount * $2 / 100.0) WHERE fund_id=$1 AND status='pending'`
	}
	res, err := r.db.ExecContext(ctx, q, fundID, newFeePct)
	if err != nil {
		return 0, err
	}
	n, _ := res.RowsAffected()
	return int(n), nil
}
