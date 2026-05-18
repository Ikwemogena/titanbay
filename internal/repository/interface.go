package repository

import (
	"context"

	"github.com/Ikwemogena/titanbay/internal/api"
)

type FundsRepository interface {
	ListFunds(context.Context) ([]api.Fund, error)
	CreateFund(context.Context, api.Fund) (api.Fund, error)
	UpdateFund(context.Context, api.Fund) (api.Fund, error)
	GetFund(context.Context, string) (api.Fund, error)
	ListInvestors(context.Context) ([]api.Investor, error)
	CreateInvestor(context.Context, api.Investor) (api.Investor, error)
	ListFundInvestments(context.Context, string) ([]api.Investment, error)
	CreateInvestment(context.Context, string, api.Investment) (api.Investment, error)
	ListTransactions(context.Context) ([]api.Transaction, error)
	ListTransactionsByFund(context.Context, string) ([]api.Transaction, error)
	ProcessTransaction(context.Context, api.ProcessTransactionInput) (api.Transaction, error)
	ReverseTransaction(context.Context, string, api.ReverseTransactionInput) (api.Transaction, error)
	UpdateFees(context.Context, string, string, bool) (int, error)
}
