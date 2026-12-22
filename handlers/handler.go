package handlers

import (
	"github.com/jcostabe/go-demo-3/model"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type Handler struct {
	cfg        *model.Config
	collection *mongo.Collection
}

func New(cfg *model.Config, col *mongo.Collection) *Handler {
	return &Handler{cfg: cfg, collection: col}
}
