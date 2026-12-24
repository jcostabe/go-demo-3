package db

import (
	"context"
	"fmt"

	"github.com/jcostabe/go-demo-3/internal/configuration"
	"github.com/jcostabe/go-demo-3/internal/model"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func Connect(ctx context.Context, cfg *configuration.Config) (*mongo.Collection, error) {

	clientOps := options.Client().ApplyURI(fmt.Sprintf("mongodb://%s:%d", cfg.DatabaseConfig.Host, cfg.DatabaseConfig.Port))
	client, err := mongo.Connect(clientOps)
	if err != nil {
		return nil, err
	}
	if err := client.Ping(ctx, nil); err != nil {
		return nil, err
	}
	return client.Database("bookstore").Collection("books"), nil
}

func Seed(ctx context.Context, col *mongo.Collection) ([]any, error) {
	books := []interface{}{
		model.Book{
			ID:     "1",
			Isbn:   "9812005321",
			Title:  "Kubernetes Training",
			Price:  "32$",
			Author: &model.Author{FirstName: "John", LastName: "Doe"},
		},
		model.Book{
			ID:     "2",
			Isbn:   "47192038471",
			Title:  "Kubernetes Training - Part 2",
			Price:  "20$",
			Author: &model.Author{FirstName: "John", LastName: "Doe"},
		},
		model.Book{
			ID:     "3",
			Isbn:   "360123401",
			Title:  "Kubernetes Training - Part 3",
			Price:  "25$",
			Author: &model.Author{FirstName: "John", LastName: "Doe"},
		},
	}
	res, err := col.InsertMany(ctx, books)
	if err != nil {
		return nil, err
	}

	return res.InsertedIDs, nil
}
