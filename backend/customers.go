package main

import (
	"net/http"
	"time"

	"github.com/stripe/stripe-go/v87"
)

type Customer struct {
	ID      string    `json:"id"`
	Name    string    `json:"name"`
	Email   string    `json:"email"`
	Created time.Time `json:"created"`
}

func customerDTO(c *stripe.Customer) Customer {
	return Customer{ID: c.ID, Name: c.Name, Email: c.Email, Created: unixTime(c.Created)}
}

// GET /api/customers
func (a *App) listCustomers(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	out := []Customer{}
	for c, err := range a.stripe.V1Customers.List(ctx, &stripe.CustomerListParams{ListParams: listLimit(50)}).All(ctx) {
		if err != nil {
			writeStripeError(w, "list customers", err)
			return
		}
		out = append(out, customerDTO(c))
	}
	writeJSON(w, http.StatusOK, out)
}

// POST /api/customers
func (a *App) createCustomer(w http.ResponseWriter, r *http.Request) {
	var req customerRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	if err := req.validate(); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	params := &stripe.CustomerCreateParams{Email: stripe.String(req.Email)}
	if req.Name != "" {
		params.Name = stripe.String(req.Name)
	}
	c, err := a.stripe.V1Customers.Create(r.Context(), params)
	if err != nil {
		writeStripeError(w, "create customer", err)
		return
	}
	writeJSON(w, http.StatusCreated, customerDTO(c))
}
