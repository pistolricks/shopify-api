package services

import (
	"log"

	"github.com/vinhluan/go-shopify-graphql"
)

type Client struct {
	Fulfillment FulfillmentService
	Products    ProductService
}

func NewClient(c *shopify.Client) Client {
	return Client{
		Fulfillment: FulfillmentService{Client: c},
		Products:    ProductService{Client: c},
	}
}

func ShopifyClient(accessToken string, storeName string, version string) *shopify.Client {

	if accessToken == "" {
		log.Fatalln("Shopify Admin API access token and/or store name not set")
	}

	if storeName == "" {
		log.Fatalln("Shopify Admin API access token and/or store name not set")
	}

	client := shopify.NewClient(storeName,
		shopify.WithToken(accessToken),
		shopify.WithVersion(version),
		shopify.WithRetries(5))

	return client
}
