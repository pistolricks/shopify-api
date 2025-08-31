package main

import (
	"context"
	"net/http"
	"time"

	"github.com/vinhluan/go-graphql-client"
	"github.com/vinhluan/go-shopify-graphql/model"
)

func (app *application) createFulfillment(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()
	var input struct {
		Fulfillment model.FulfillmentV2Input `json:"fulfillment"`
	}
	if err := app.readJSON(w, r, &input); err != nil {
		app.badRequestResponse(w, r, err)
		return
	}

	if err := app.shopify.Fulfillment.Create(ctx, input.Fulfillment); err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}

	_ = app.writeJSON(w, http.StatusCreated, envelope{"status": "created"}, nil)
}

func (app *application) updateTrackingHandler(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()
	var input struct {
		FulfillmentId            string                         `json:"fulfillmentId"`
		NotifyCustomer           graphql.Boolean                `json:"notifyCustomer"`
		FulfillmentTrackingInput model.FulfillmentTrackingInput `json:"trackingInfoInput"`
	}
	if err := app.readJSON(w, r, &input); err != nil {
		app.badRequestResponse(w, r, err)
		return
	}

	if err := app.shopify.Fulfillment.TrackingUpdate(ctx, input.FulfillmentId, input.FulfillmentTrackingInput, input.NotifyCustomer); err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}

	_ = app.writeJSON(w, http.StatusOK, envelope{"status": "updated"}, nil)
}
