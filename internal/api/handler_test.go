package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type fakeService struct {
	listFundsErr           error
	createFundErr          error
	updateFundErr          error
	getFundErr             error
	listInvestorsErr       error
	createInvestorErr      error
	listFundInvestmentsErr error
	createInvestmentErr    error
	listTransactionsErr    error
	processTransactionErr  error
	reverseTransactionErr  error
	totalValueErr          error
	recalculateErr         error

	createFund          Fund
	updateFund          Fund
	getFund             Fund
	createInvestor      Investor
	listFundInvestments []Investment
	createInvestment    Investment
	listFunds           []Fund
	listInvestors       []Investor
	listTransactions    []Transaction
	processTransaction  Transaction
	reverseTransaction  Transaction
	totalValueResponse  TotalValueResponse
	recalculateResponse RecalculateFeesResponse
}

func (f fakeService) ListFunds(context.Context) ([]Fund, error) { return f.listFunds, f.listFundsErr }
func (f fakeService) CreateFund(context.Context, Fund) (Fund, error) {
	return f.createFund, f.createFundErr
}
func (f fakeService) UpdateFund(context.Context, Fund) (Fund, error) {
	return f.updateFund, f.updateFundErr
}
func (f fakeService) GetFund(context.Context, string) (Fund, error) { return f.getFund, f.getFundErr }
func (f fakeService) ListInvestors(context.Context) ([]Investor, error) {
	return f.listInvestors, f.listInvestorsErr
}
func (f fakeService) CreateInvestor(context.Context, Investor) (Investor, error) {
	return f.createInvestor, f.createInvestorErr
}
func (f fakeService) ListFundInvestments(context.Context, string) ([]Investment, error) {
	return f.listFundInvestments, f.listFundInvestmentsErr
}
func (f fakeService) CreateInvestment(context.Context, string, Investment) (Investment, error) {
	return f.createInvestment, f.createInvestmentErr
}
func (f fakeService) ProcessTransaction(context.Context, ProcessTransactionInput) (Transaction, error) {
	return f.processTransaction, f.processTransactionErr
}
func (f fakeService) ListTransactions(context.Context) ([]Transaction, error) {
	return f.listTransactions, f.listTransactionsErr
}
func (f fakeService) ReverseTransaction(context.Context, string, ReverseTransactionInput) (Transaction, error) {
	return f.reverseTransaction, f.reverseTransactionErr
}
func (f fakeService) FundTotalValue(context.Context, string, bool) (TotalValueResponse, error) {
	return f.totalValueResponse, f.totalValueErr
}
func (f fakeService) RecalculateFees(context.Context, string, string, bool) (RecalculateFeesResponse, error) {
	return f.recalculateResponse, f.recalculateErr
}

const validUUID = "550e8400-e29b-41d4-a716-446655440000"

func TestCreateFund(t *testing.T) {
	h := NewHandler(fakeService{createFund: Fund{ID: validUUID}})
	req := httptest.NewRequest(http.MethodPost, "/funds", strings.NewReader(`{"name":"Titanbay Growth Fund III","vintage_year":2026,"target_size_usd":300000000.00,"status":"Fundraising"}`))
	rec := httptest.NewRecorder()
	h.Routes().ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d", rec.Code)
	}

	var out Fund
	if err := json.NewDecoder(rec.Body).Decode(&out); err != nil {
		t.Fatal(err)
	}
	if out.ID != validUUID {
		t.Fatalf("expected id %q, got %q", validUUID, out.ID)
	}
}

func TestUpdateFund(t *testing.T) {
	h := NewHandler(fakeService{updateFund: Fund{ID: validUUID, Name: "Updated Fund"}})
	req := httptest.NewRequest(http.MethodPut, "/funds", strings.NewReader(`{"id":"550e8400-e29b-41d4-a716-446655440000","name":"Updated Fund","vintage_year":2027,"target_size_usd":310000000.00,"status":"Investing"}`))
	rec := httptest.NewRecorder()
	h.Routes().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}

	var out Fund
	if err := json.NewDecoder(rec.Body).Decode(&out); err != nil {
		t.Fatal(err)
	}
	if out.ID != validUUID || out.Name != "Updated Fund" {
		t.Fatalf("unexpected response: %#v", out)
	}
}

func TestValidationFailuresReturn400(t *testing.T) {
	cases := []struct {
		name   string
		method string
		path   string
		body   string
	}{
		{"missing fund fields", http.MethodPost, "/funds", `{"name":"","vintage_year":0,"target_size_usd":"","status":""}`},
		{"invalid fund enum", http.MethodPost, "/funds", `{"name":"Titanbay","vintage_year":2026,"target_size_usd":1000000,"status":"Open"}`},
		{"missing investor email", http.MethodPost, "/investors", `{"name":"CalPERS","investor_type":"Institution","email":""}`},
		{"invalid investor enum", http.MethodPost, "/investors", `{"name":"CalPERS","investor_type":"Retail","email":"privateequity@calpers.ca.gov"}`},
		{"missing investment fields", http.MethodPost, "/funds/" + validUUID + "/investments", `{"investor_id":"","amount_usd":"","investment_date":""}`},
		{"missing transaction fields", http.MethodPost, "/transactions/process", `{"fund_id":"","amount":"","fee_percentage":"","auto_calculate_fees":true}`},
		{"missing recalc fields", http.MethodPost, "/admin/recalculate-fees", `{"fund_id":"","new_fee_percentage":"","apply_retroactively":true}`},
		{"trailing json", http.MethodPost, "/funds", `{"name":"Titanbay","vintage_year":2026,"target_size_usd":1000000,"status":"Fundraising"} garbage`},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			h := NewHandler(fakeService{})
			req := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
			rec := httptest.NewRecorder()
			h.Routes().ServeHTTP(rec, req)
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("expected 400, got %d", rec.Code)
			}
		})
	}
}

func TestInvalidUUIDPathReturns400(t *testing.T) {
	cases := []struct {
		name   string
		method string
		path   string
	}{
		{"fund", http.MethodGet, "/funds/not-a-uuid"},
		{"fund investments", http.MethodPost, "/funds/not-a-uuid/investments"},
		{"fund total value", http.MethodGet, "/funds/not-a-uuid/total-value"},
		{"reverse transaction", http.MethodPut, "/transactions/not-a-uuid/reverse"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			h := NewHandler(fakeService{})
			req := httptest.NewRequest(tc.method, tc.path, nil)
			rec := httptest.NewRecorder()
			h.Routes().ServeHTTP(rec, req)
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("expected 400, got %d", rec.Code)
			}
		})
	}
}

func TestEmptyListsReturnEmptyArrays(t *testing.T) {
	h := NewHandler(fakeService{
		listFunds:           []Fund{},
		listInvestors:       []Investor{},
		listTransactions:    []Transaction{},
		listFundInvestments: []Investment{},
	})

	cases := []struct {
		name string
		path string
	}{
		{"funds", "/funds"},
		{"investors", "/investors"},
		{"transactions", "/transactions"},
		{"investments", "/funds/" + validUUID + "/investments"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, tc.path, nil)
			rec := httptest.NewRecorder()
			h.Routes().ServeHTTP(rec, req)
			if rec.Code != http.StatusOK {
				t.Fatalf("expected 200, got %d", rec.Code)
			}
			if got := strings.TrimSpace(rec.Body.String()); got != "[]" {
				t.Fatalf("expected [], got %s", got)
			}
		})
	}
}

func TestNotFoundMappings(t *testing.T) {
	cases := []struct {
		name string
		path string
		h    *Handler
		want int
	}{
		{"fund", "/funds/" + validUUID, NewHandler(fakeService{getFundErr: ErrNotFound}), http.StatusNotFound},
		{"fund investments", "/funds/" + validUUID + "/investments", NewHandler(fakeService{listFundInvestmentsErr: ErrNotFound}), http.StatusNotFound},
		{"reverse transaction", "/transactions/" + validUUID + "/reverse", NewHandler(fakeService{reverseTransactionErr: ErrNotFound}), http.StatusNotFound},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var req *http.Request
			if tc.name == "reverse transaction" {
				req = httptest.NewRequest(http.MethodPut, tc.path, strings.NewReader(`{"reason":"bad data","refund_fees":true}`))
			} else {
				req = httptest.NewRequest(http.MethodGet, tc.path, nil)
			}
			rec := httptest.NewRecorder()
			tc.h.Routes().ServeHTTP(rec, req)
			if rec.Code != tc.want {
				t.Fatalf("expected %d, got %d", tc.want, rec.Code)
			}
		})
	}
}

func TestInternalErrorsAreGeneric(t *testing.T) {
	h := NewHandler(fakeService{listFundsErr: context.Canceled})
	req := httptest.NewRequest(http.MethodGet, "/funds", nil)
	rec := httptest.NewRecorder()
	h.Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", rec.Code)
	}
	var out map[string]string
	if err := json.NewDecoder(rec.Body).Decode(&out); err != nil {
		t.Fatal(err)
	}
	if out["message"] != "internal server error" {
		t.Fatalf("expected generic internal error message, got %q", out["message"])
	}
}

func TestTransactionsReverseNonPutReturns404(t *testing.T) {
	h := NewHandler(fakeService{})
	req := httptest.NewRequest(http.MethodGet, "/transactions/"+validUUID+"/reverse", nil)
	rec := httptest.NewRecorder()
	h.Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", rec.Code)
	}
}

func TestInvalidQueryBoolReturns400(t *testing.T) {
	h := NewHandler(fakeService{})
	req := httptest.NewRequest(http.MethodGet, "/funds/"+validUUID+"/total-value?include_pending=maybe", nil)
	rec := httptest.NewRecorder()
	h.Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestReverseTransactionRequiresReason(t *testing.T) {
	h := NewHandler(fakeService{})
	req := httptest.NewRequest(http.MethodPut, "/transactions/"+validUUID+"/reverse", strings.NewReader(`{"reason":"  ","refund_fees":true}`))
	rec := httptest.NewRecorder()
	h.Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}
