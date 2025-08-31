package services

import (
	"context"
	"fmt"

	"github.com/vinhluan/go-graphql-client"
	"github.com/vinhluan/go-shopify-graphql"
	"github.com/vinhluan/go-shopify-graphql/model"
)

type FulfillmentService struct {
	Client *shopify.Client
}

type mutationFulfillmentCreateV2 struct {
	FulfillmentCreateV2Result struct {
		UserErrors []model.UserError `json:"userErrors,omitempty"`
	} `graphql:"fulfillmentCreateV2(fulfillment: $fulfillment)" json:"fulfillmentCreateV2"`
}

func (s *FulfillmentService) Create(ctx context.Context, fulfillment model.FulfillmentV2Input) error {
	m := mutationFulfillmentCreateV2{}

	err := s.Client.Fulfillment.Create(ctx, fulfillment)
	if err != nil {
		return fmt.Errorf("mutation: %w", err)
	}

	if len(m.FulfillmentCreateV2Result.UserErrors) > 0 {
		return fmt.Errorf("UserErrors: %+v", m.FulfillmentCreateV2Result.UserErrors)
	}

	return nil
}

type mutationFulfillmentTrackingInfoUpdate struct {
	FulfillmentTrackingInfoUpdateResult struct {
		UserErrors []model.UserError `json:"userErrors,omitempty"`
	} `graphql:"fulfillmentTrackingInfoUpdate(fulfillmentId: $fulfillmentId, trackingInfoInput: $trackingInfoInput, notifyCustomer: $notifyCustomer)" json:"fulfillmentTrackingInfoUpdate"`
}

func (s *FulfillmentService) TrackingUpdate(ctx context.Context, fulfillmentId string, trackingInfoInput model.FulfillmentTrackingInput, notifyCustomer graphql.Boolean) error {

	m := mutationFulfillmentTrackingInfoUpdate{}

	vars := map[string]interface{}{
		"fulfillmentId":     fulfillmentId,
		"trackingInfoInput": trackingInfoInput,
		"notifyCustomer":    notifyCustomer,
	}
	err := s.Client.Mutate(ctx, &m, vars)
	if err != nil {
		return fmt.Errorf("mutation: %w", err)
	}

	if len(m.FulfillmentTrackingInfoUpdateResult.UserErrors) > 0 {
		return fmt.Errorf("UserErrors: %+v", m.FulfillmentTrackingInfoUpdateResult.UserErrors)
	}

	return nil
}
