package handler

import (
	"encoding/json"
	"io"
	"net/http"
	"time"

	"github.com/gorilla/mux"
	"github.com/jcostabe/go-demo-3/internal/model"
	"github.com/sirupsen/logrus"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func (h *Handler) GetBooks(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	logrus.Infof("Request /api/books")
	w.Header().Set("Content-Type", "application/json")

	findOptions := options.Find()
	findOptions.SetLimit(5)

	var results []*model.Book

	cur, err := h.collection.Find(r.Context(), bson.D{{}}, findOptions)
	if err != nil {
		logrus.Panic(err)
	}

	for cur.Next(r.Context()) {
		var elem model.Book
		err := cur.Decode(&elem)
		if err != nil {
			logrus.Panic(err)
		}

		results = append(results, &elem)
	}

	if err := cur.Err(); err != nil {
		logrus.Panic(err)
	}

	cur.Close(r.Context())

	logrus.Infof("Found multiple documents (array of pointers): %v", results)
	json.NewEncoder(w).Encode(results)
	logrus.Infof("Elapsed time of /api/book response: %v", time.Since(start))

}

func (h *Handler) GetBook(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	logrus.Infof("Request /api/book")
	w.Header().Set("Content-Type", "application/json")
	params := mux.Vars(r)

	var result model.Book

	filter := bson.D{{"isbn", params["isbn"]}}

	err := h.collection.FindOne(r.Context(), filter).Decode(&result)
	if err != nil {
		logrus.Infof("Book with ID %v not found", params["isbn"])
	}

	if result.Isbn != "" {
		logrus.Infof("Found a single document: %+v", result)
		json.NewEncoder(w).Encode(result)

	} else {
		io.WriteString(w, "Book not found")

	}
	logrus.Infof("Elapsed time of /api/book response: %v", time.Since(start))

}

func (h *Handler) CreateBook(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	logrus.Infof("Request: Creating a new entry in book store")

	w.Header().Set("Content-Type", "application/json")
	vars := r.URL.Query()

	idParam := vars.Get("id")
	isbnParam := vars.Get("isbn")
	titleParam := vars.Get("title")
	priceParam := vars.Get("price")
	authorNameParam := vars.Get("author_name")
	authorLastameParam := vars.Get("author_lastname")

	book := model.Book{
		ID:    idParam,
		Isbn:  isbnParam,
		Title: titleParam,
		Price: priceParam,
		Author: &model.Author{
			FirstName: authorNameParam,
			LastName:  authorLastameParam},
	}

	insertResult, err := h.collection.InsertOne(r.Context(), book)
	if err != nil {
		logrus.Fatal(err)
	}

	json.NewEncoder(w).Encode("Book entry created successfully")

	logrus.Infof("Book had been inserted: %v", insertResult.InsertedID)
	logrus.Infof("Elapsed time of /api/books response: %v", time.Since(start))

}

func (h *Handler) UpdateBook(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	logrus.Infof("Request: Update book")

	w.Header().Set("Content-Type", "application/json")
	vars := r.URL.Query()

	idParam := vars.Get("id")
	priceParam := vars.Get("price")

	filter := bson.D{{"id", idParam}}

	updateResult, err := h.collection.UpdateOne(r.Context(), filter, bson.D{
		{"$set", bson.D{
			{"price", priceParam},
		}},
	})
	if err != nil {
		logrus.Fatal(err)
	}

	json.NewEncoder(w).Encode("Price updated")

	logrus.Infof("Matched %v documents and updated %v documents.\n", updateResult.MatchedCount, updateResult.ModifiedCount)
}

func (h *Handler) DeleteBook(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	w.Header().Set("Content-Type", "application/json")
	logrus.Infof("Request: Delete book in book store")

	vars := r.URL.Query()

	isbnParam := vars.Get("isbn")

	deleteResult, err := h.collection.DeleteMany(r.Context(), bson.D{{"isbn", isbnParam}})
	if err != nil {
		logrus.Fatal(err)
	}

	json.NewEncoder(w).Encode("Book entry deleted successfully")

	logrus.Infof("Deleted %v documents in the books collection", deleteResult.DeletedCount)
	logrus.Infof("Elapsed time of /api/deletion response: %v", time.Since(start))

}

func (h *Handler) DeleteBooks(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	w.Header().Set("Content-Type", "application/json")
	logrus.Infof("Request: Delete all books")

	deleteResult, err := h.collection.DeleteMany(r.Context(), bson.D{{}})
	if err != nil {
		logrus.Fatal(err)
	}

	json.NewEncoder(w).Encode("Book entries deleted successfully")

	logrus.Infof("Deleted %v documents in the books collection", deleteResult.DeletedCount)
	logrus.Infof("Elapsed time of /api/deletion response: %v", time.Since(start))

}
