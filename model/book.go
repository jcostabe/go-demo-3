package model

type Book struct {
	ID     string  `bson:"id"`
	Isbn   string  `bson:"isbn"`
	Title  string  `bson:"title"`
	Price  string  `bson:"price"`
	Author *Author `bson:"author"`
}

type Author struct {
	FirstName string `bson:"firstname"`
	LastName  string `bson:"lastname"`
}
