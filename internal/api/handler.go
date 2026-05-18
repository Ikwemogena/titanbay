package api

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	_ "github.com/Ikwemogena/titanbay/docs"
	httpSwagger "github.com/swaggo/http-swagger"
)

type Handler struct{ svc APIService }

var uuidRE = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[1-5][0-9a-fA-F]{3}-[89abAB][0-9a-fA-F]{3}-[0-9a-fA-F]{12}$`)

type APIService interface {
	ListFunds(context.Context) ([]Fund, error)
	CreateFund(context.Context, Fund) (Fund, error)
	UpdateFund(context.Context, Fund) (Fund, error)
	GetFund(context.Context, string) (Fund, error)
	ListInvestors(context.Context) ([]Investor, error)
	CreateInvestor(context.Context, Investor) (Investor, error)
	ListFundInvestments(context.Context, string) ([]Investment, error)
	CreateInvestment(context.Context, string, Investment) (Investment, error)
	ProcessTransaction(context.Context, ProcessTransactionInput) (Transaction, error)
	ListTransactions(context.Context) ([]Transaction, error)
	ReverseTransaction(context.Context, string, ReverseTransactionInput) (Transaction, error)
	FundTotalValue(context.Context, string, bool) (TotalValueResponse, error)
	RecalculateFees(context.Context, string, string, bool) (RecalculateFeesResponse, error)
}

func NewHandler(svc APIService) *Handler { return &Handler{svc: svc} }

func (h *Handler) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /docs/", httpSwagger.Handler())
	mux.HandleFunc("GET /funds", h.listFunds)
	mux.HandleFunc("POST /funds", h.createFund)
	mux.HandleFunc("PUT /funds", h.updateFund)
	mux.HandleFunc("/funds/", h.fundsSubroutes)
	mux.HandleFunc("GET /investors", h.listInvestors)
	mux.HandleFunc("POST /investors", h.createInvestor)
	mux.HandleFunc("GET /transactions", h.listTransactions)
	mux.HandleFunc("POST /transactions/process", h.processTransaction)
	mux.HandleFunc("/transactions/", h.transactionsSubroutes)
	mux.HandleFunc("POST /admin/recalculate-fees", h.recalculateFees)
	return withJSON(mux)
}

func withLogging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		lrw := &loggingResponseWriter{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(lrw, r)
		log.Printf("%s %s %d %s", r.Method, r.URL.Path, lrw.status, time.Since(start).Round(time.Millisecond))
	})
}

type loggingResponseWriter struct {
	http.ResponseWriter
	status int
}

func (w *loggingResponseWriter) WriteHeader(status int) {
	w.status = status
	w.ResponseWriter.WriteHeader(status)
}

func (h *Handler) transactionsSubroutes(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/transactions/")
	if strings.HasSuffix(path, "/reverse") && r.Method == http.MethodPut {
		h.reverseTransaction(w, r)
		return
	}
	http.NotFound(w, r)
}

func (h *Handler) fundsSubroutes(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/funds/")
	parts := strings.Split(strings.Trim(path, "/"), "/")
	if len(parts) == 2 && parts[1] == "investments" && r.Method == http.MethodGet {
		if !isUUID(parts[0]) {
			writeError(w, 400, "validation_error", "invalid fund_id")
			return
		}
		h.listFundInvestments(w, r, parts[0])
		return
	}
	if len(parts) == 2 && parts[1] == "investments" && r.Method == http.MethodPost {
		if !isUUID(parts[0]) {
			writeError(w, 400, "validation_error", "invalid fund_id")
			return
		}
		h.createInvestment(w, r, parts[0])
		return
	}
	if len(parts) == 2 && parts[1] == "total-value" && r.Method == http.MethodGet {
		if !isUUID(parts[0]) {
			writeError(w, 400, "validation_error", "invalid fund_id")
			return
		}
		h.fundTotalValue(w, r, parts[0])
		return
	}
	if len(parts) == 1 && r.Method == http.MethodGet {
		if !isUUID(parts[0]) {
			writeError(w, 400, "validation_error", "invalid fund_id")
			return
		}
		h.getFund(w, r, parts[0])
		return
	}
	http.NotFound(w, r)
}

func decodeJSON(r *http.Request, dst any) error {
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return err
	}
	if tok, err := dec.Token(); err != io.EOF {
		if err == nil {
			return fmt.Errorf("unexpected trailing data after JSON object: %v", tok)
		}
		return err
	}
	return nil
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, map[string]string{"error": code, "message": message})
}

func mustQueryBool(r *http.Request, key string) (bool, error) {
	v := strings.TrimSpace(r.URL.Query().Get(key))
	if v == "" {
		return false, nil
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		return false, err
	}
	return b, nil
}

func withJSON(next http.Handler) http.Handler {
	return withLogging(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		next.ServeHTTP(w, r)
	}))
}

// listFunds godoc
// @Summary List all funds
// @Tags funds
// @Produce json
// @Success 200 {array} Fund
// @Router /funds [get]
func (h *Handler) listFunds(w http.ResponseWriter, r *http.Request) {
	out, err := h.svc.ListFunds(r.Context())
	if err != nil {
		log.Printf("listFunds failed: %v", err)
		writeError(w, 500, "internal_error", "internal server error")
		return
	}
	writeJSON(w, 200, out)
}

// createFund godoc
// @Summary Create a fund
// @Tags funds
// @Accept json
// @Produce json
// @Param fund body Fund true "Fund payload"
// @Success 201 {object} Fund
// @Failure 400 {object} map[string]string
// @Router /funds [post]
func (h *Handler) createFund(w http.ResponseWriter, r *http.Request) {
	var in Fund
	if err := decodeJSON(r, &in); err != nil {
		writeError(w, 400, "bad_request", err.Error())
		return
	}
	if err := validateFund(in, false); err != nil {
		writeError(w, 400, "validation_error", err.Error())
		return
	}
	out, err := h.svc.CreateFund(r.Context(), in)
	if err != nil {
		writeError(w, 400, "invalid_fund", err.Error())
		return
	}
	writeJSON(w, 201, out)
}

// updateFund godoc
// @Summary Update a fund
// @Tags funds
// @Accept json
// @Produce json
// @Param fund body Fund true "Fund payload"
// @Success 200 {object} Fund
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Router /funds [put]
func (h *Handler) updateFund(w http.ResponseWriter, r *http.Request) {
	var in Fund
	if err := decodeJSON(r, &in); err != nil {
		writeError(w, 400, "bad_request", err.Error())
		return
	}
	if err := validateFund(in, true); err != nil {
		writeError(w, 400, "validation_error", err.Error())
		return
	}
	out, err := h.svc.UpdateFund(r.Context(), in)
	if err != nil {
		writeError(w, 404, "not_found", err.Error())
		return
	}
	writeJSON(w, 200, out)
}

// getFund godoc
// @Summary Get a fund by ID
// @Tags funds
// @Produce json
// @Param id path string true "Fund ID"
// @Success 200 {object} Fund
// @Failure 404 {object} map[string]string
// @Router /funds/{id} [get]
func (h *Handler) getFund(w http.ResponseWriter, r *http.Request, id string) {
	out, err := h.svc.GetFund(r.Context(), id)
	if err != nil {
		writeError(w, 404, "not_found", err.Error())
		return
	}
	writeJSON(w, 200, out)
}

// listInvestors godoc
// @Summary List all investors
// @Tags investors
// @Produce json
// @Success 200 {array} Investor
// @Router /investors [get]
func (h *Handler) listInvestors(w http.ResponseWriter, r *http.Request) {
	out, err := h.svc.ListInvestors(r.Context())
	if err != nil {
		log.Printf("listInvestors failed: %v", err)
		writeError(w, 500, "internal_error", "internal server error")
		return
	}
	writeJSON(w, 200, out)
}

// createInvestor godoc
// @Summary Create an investor
// @Tags investors
// @Accept json
// @Produce json
// @Param investor body Investor true "Investor payload"
// @Success 201 {object} Investor
// @Failure 400 {object} map[string]string
// @Router /investors [post]
func (h *Handler) createInvestor(w http.ResponseWriter, r *http.Request) {
	var in Investor
	if err := decodeJSON(r, &in); err != nil {
		writeError(w, 400, "bad_request", err.Error())
		return
	}
	if err := validateInvestor(in); err != nil {
		writeError(w, 400, "validation_error", err.Error())
		return
	}
	out, err := h.svc.CreateInvestor(r.Context(), in)
	if err != nil {
		writeError(w, 400, "invalid_investor", err.Error())
		return
	}
	writeJSON(w, 201, out)
}

// listFundInvestments godoc
// @Summary List investments for a fund
// @Tags investments
// @Produce json
// @Param fund_id path string true "Fund ID"
// @Success 200 {array} Investment
// @Router /funds/{fund_id}/investments [get]
func (h *Handler) listFundInvestments(w http.ResponseWriter, r *http.Request, fundID string) {
	out, err := h.svc.ListFundInvestments(r.Context(), fundID)
	if err != nil {
		if err == ErrNotFound {
			writeError(w, 404, "not_found", err.Error())
			return
		}
		writeError(w, 500, "internal_error", err.Error())
		return
	}
	writeJSON(w, 200, out)
}

// createInvestment godoc
// @Summary Create an investment for a fund
// @Tags investments
// @Accept json
// @Produce json
// @Param fund_id path string true "Fund ID"
// @Param investment body Investment true "Investment payload"
// @Success 201 {object} Investment
// @Failure 400 {object} map[string]string
// @Router /funds/{fund_id}/investments [post]
func (h *Handler) createInvestment(w http.ResponseWriter, r *http.Request, fundID string) {
	var in Investment
	if err := decodeJSON(r, &in); err != nil {
		writeError(w, 400, "bad_request", err.Error())
		return
	}
	if err := validateInvestment(in); err != nil {
		writeError(w, 400, "validation_error", err.Error())
		return
	}
	out, err := h.svc.CreateInvestment(r.Context(), fundID, in)
	if err != nil {
		if err == ErrNotFound {
			writeError(w, 404, "not_found", err.Error())
			return
		}
		writeError(w, 400, "invalid_investment", err.Error())
		return
	}
	writeJSON(w, 201, out)
}

// processTransaction godoc
// @Summary Process a transaction
// @Tags transactions
// @Accept json
// @Produce json
// @Param transaction body ProcessTransactionInput true "Transaction payload"
// @Success 201 {object} Transaction
// @Failure 400 {object} map[string]string
// @Router /transactions/process [post]
func (h *Handler) processTransaction(w http.ResponseWriter, r *http.Request) {
	var in ProcessTransactionInput
	if err := decodeJSON(r, &in); err != nil {
		writeError(w, 400, "bad_request", err.Error())
		return
	}
	if err := validateTransactionInput(in); err != nil {
		writeError(w, 400, "validation_error", err.Error())
		return
	}
	out, err := h.svc.ProcessTransaction(r.Context(), in)
	if err != nil {
		writeError(w, 400, "invalid_transaction", err.Error())
		return
	}
	writeJSON(w, 201, out)
}

// listTransactions godoc
// @Summary List transactions
// @Tags transactions
// @Produce json
// @Success 200 {array} Transaction
// @Router /transactions [get]
func (h *Handler) listTransactions(w http.ResponseWriter, r *http.Request) {
	out, err := h.svc.ListTransactions(r.Context())
	if err != nil {
		log.Printf("listTransactions failed: %v", err)
		writeError(w, 500, "internal_error", "internal server error")
		return
	}
	writeJSON(w, 200, out)
}

// reverseTransaction godoc
// @Summary Reverse a transaction
// @Tags transactions
// @Accept json
// @Produce json
// @Param transaction_id path string true "Transaction ID"
// @Param reversal body ReverseTransactionInput true "Reversal payload"
// @Success 200 {object} Transaction
// @Failure 409 {object} map[string]string
// @Router /transactions/{transaction_id}/reverse [put]
func (h *Handler) reverseTransaction(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/transactions/")
	id = strings.TrimSuffix(id, "/reverse")
	if !isUUID(id) {
		writeError(w, 400, "validation_error", "invalid transaction_id")
		return
	}
	var in ReverseTransactionInput
	if err := decodeJSON(r, &in); err != nil {
		writeError(w, 400, "bad_request", err.Error())
		return
	}
	if strings.TrimSpace(in.Reason) == "" {
		writeError(w, 400, "validation_error", "reason is required")
		return
	}
	out, err := h.svc.ReverseTransaction(r.Context(), id, in)
	if err != nil {
		if err == ErrNotFound {
			writeError(w, 404, "not_found", err.Error())
			return
		}
		writeError(w, 409, "cannot_reverse", err.Error())
		return
	}
	writeJSON(w, 200, out)
}

// fundTotalValue godoc
// @Summary Get fund total value
// @Description Returns the value of transactions for a fund. With include_pending omitted or false, total_value sums only completed transactions. With include_pending=true, total_value sums completed plus pending transactions. pending_value always reports the subtotal of pending transactions.
// @Tags funds
// @Produce json
// @Param fund_id path string true "Fund ID"
// @Param include_pending query bool false "Include pending transactions"
// @Success 200 {object} TotalValueResponse
// @Router /funds/{fund_id}/total-value [get]
func (h *Handler) fundTotalValue(w http.ResponseWriter, r *http.Request, fundID string) {
	includePending, err := mustQueryBool(r, "include_pending")
	if err != nil {
		writeError(w, 400, "validation_error", "invalid include_pending")
		return
	}
	out, err := h.svc.FundTotalValue(r.Context(), fundID, includePending)
	if err != nil {
		log.Printf("fundTotalValue failed: fund_id=%s err=%v", fundID, err)
		writeError(w, 500, "internal_error", "internal server error")
		return
	}
	writeJSON(w, 200, out)
}

// recalculateFees godoc
// @Summary Recalculate fees for a fund
// @Tags admin
// @Accept json
// @Produce json
// @Param request body RecalculateFeesInput true "Recalculate fees payload"
// @Success 200 {object} RecalculateFeesResponse
// @Failure 400 {object} map[string]string
// @Router /admin/recalculate-fees [post]
func (h *Handler) recalculateFees(w http.ResponseWriter, r *http.Request) {
	var in RecalculateFeesInput
	if err := decodeJSON(r, &in); err != nil {
		writeError(w, 400, "bad_request", err.Error())
		return
	}
	if err := validateRecalculateInput(in.FundID, in.NewFeePercentage); err != nil {
		writeError(w, 400, "validation_error", err.Error())
		return
	}
	out, err := h.svc.RecalculateFees(r.Context(), in.FundID, in.NewFeePercentage, in.ApplyRetroactively)
	if err != nil {
		log.Printf("recalculateFees failed: fund_id=%s err=%v", in.FundID, err)
		writeError(w, 500, "internal_error", "internal server error")
		return
	}
	writeJSON(w, 200, out)
}

func validateFund(in Fund, requireID bool) error {
	if requireID && !isUUID(in.ID) {
		return errString("id is required")
	}
	if in.Name == "" || in.TargetSizeUSD == "" || in.Status == "" || in.VintageYear == 0 {
		return errString("missing required fund fields")
	}
	switch in.Status {
	case FundStatusFundraising, FundStatusInvesting, FundStatusClosed:
	default:
		return errString("invalid status")
	}
	if v, err := strconv.ParseFloat(in.TargetSizeUSD.String(), 64); err != nil || v < 0 {
		return errString("invalid target_size_usd")
	}
	return nil
}

func validateInvestor(in Investor) error {
	if in.Name == "" || in.Email == "" || in.InvestorType == "" {
		return errString("missing required investor fields")
	}
	switch in.InvestorType {
	case InvestorTypeIndividual, InvestorTypeInstitution, InvestorTypeFamilyOffice:
	default:
		return errString("invalid investor_type")
	}
	return nil
}

func validateInvestment(in Investment) error {
	if !isUUID(in.InvestorID) || in.AmountUSD == "" || in.InvestmentDate == "" {
		return errString("missing required investment fields")
	}
	if v, err := strconv.ParseFloat(in.AmountUSD.String(), 64); err != nil || v <= 0 {
		return errString("invalid amount_usd")
	}
	return nil
}

func validateTransactionInput(in ProcessTransactionInput) error {
	if !isUUID(in.FundID) || in.Amount == "" || in.FeePercentage == "" {
		return errString("missing required transaction fields")
	}
	if v, err := strconv.ParseFloat(in.Amount.String(), 64); err != nil || v <= 0 {
		return errString("invalid amount")
	}
	if v, err := strconv.ParseFloat(in.FeePercentage.String(), 64); err != nil || v < 0 {
		return errString("invalid fee_percentage")
	}
	return nil
}

func validateRecalculateInput(fundID, fee string) error {
	if !isUUID(fundID) || fee == "" {
		return errString("missing required recalculate fields")
	}
	if v, err := strconv.ParseFloat(fee, 64); err != nil || v < 0 {
		return errString("invalid new_fee_percentage")
	}
	return nil
}

type errString string

func (e errString) Error() string { return string(e) }

func isUUID(v string) bool { return uuidRE.MatchString(v) }
