package handler

import (
	"github.com/jcostabe/go-demo-3/internal/configuration"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type Handler struct {
	cfg        *configuration.Config
	collection *mongo.Collection
}

func New(cfg *configuration.Config, col *mongo.Collection) *Handler {
	return &Handler{cfg: cfg, collection: col}
}
