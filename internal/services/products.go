package services

import (
	"context"

	"github.com/pistolricks/shopify-api/internal/data"
	"github.com/vinhluan/go-shopify-graphql"
	"github.com/vinhluan/go-shopify-graphql/model"
)

type ProductService struct {
	Client *shopify.Client
}

func (s ProductService) GetAllProducts(title string, filters data.Filters) ([]*model.Product, error) {

	products, err := s.Client.Product.List(context.Background(), "")
	if err != nil {
		panic(err)
	}

	return products, err
}
