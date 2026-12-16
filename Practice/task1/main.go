package main 

import (
	"errors"
	"fmt"
	"log"

	"context"
	"encoding/json"
	"net/http"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

// TODO. Реализовать REST API CRUD для коллекции "Книги"

const port = ":3000"

type Book struct {
	//ID        string `json:"_id"`
	ID        bson.ObjectID `bson:"_id"`
	Title     string        `json:"title"`
	Author    string        `json:"author"`
	ISBN      string        `json:"isbn"`
	Publisher string        `json:"publisher"`
	Year      int           `json:"year"`
}

func GetBooks(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	books := getBooksMongo()
	if books == nil {
		http.NotFound(w, r)
	}
	json.NewEncoder(w).Encode(books)
}
func getBooksMongo() []Book {
	ctx := context.TODO()
	opts := options.Client().ApplyURI("mongodb://localhost:27017")
	// Get client to work to mongodb server
	client, err := mongo.Connect(opts)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Disconnect(ctx) // close current connection
	// Create new datebase and new collection
	bsDB := client.Database("booksdb")
	booksCollection := bsDB.Collection("books")

	cursor, _ := booksCollection.Find(ctx, bson.M{})
	var bs []Book
	for cursor.Next(ctx) {
		var b Book
		if err := cursor.Decode(&b); err != nil {
			log.Fatal(err)
		}
		bs = append(bs, b) // добавляем в срез
	}
	return bs
}

func GetBookById(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	id := r.URL.Query().Get("id")
	book := getBookByIdMongo(id)
	json.NewEncoder(w).Encode(book)
	http.Error(w, fmt.Sprintf("Book with id=%s not found", id), http.StatusNotFound)
}
func getBookByIdMongo(id string) Book {
	ctx := context.TODO()
	opts := options.Client().ApplyURI("mongodb://localhost:27017")
	// Get client to work to mongodb server
	client, err := mongo.Connect(opts)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Disconnect(ctx) // close current connection
	// Create new datebase and new collection
	bsDB := client.Database("booksdb")
	booksCollection := bsDB.Collection("books")
	objectID, err := bson.ObjectIDFromHex(id)
	var b Book
	err = booksCollection.FindOne(ctx, bson.M{"_id": bson.M{"$eq": objectID}}).Decode(&b)
	return b
}

func ceateBookMongo(b Book) Book {
	ctx := context.TODO()
	opts := options.Client().ApplyURI("mongodb://localhost:27017")
	// Get client to work to mongodb server
	client, err := mongo.Connect(opts)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Disconnect(ctx) // close current connection
	// Create new datebase and new collection
	bsDB := client.Database("booksdb")
	booksCollection := bsDB.Collection("books")
	//-----------------------

	newDoc := bson.D{{Key: "title", Value: b.Title},
		{Key: "author", Value: b.Author},
		{Key: "isbn", Value: b.ISBN},
		{Key: "publisher", Value: b.Publisher},
		{Key: "year", Value: b.Year}}

	r1, err := booksCollection.InsertOne(ctx, newDoc)
	if err != nil {
		log.Fatal(err)
	}
	oid, _ := r1.InsertedID.(bson.ObjectID)
	b.ID = oid //.String()
	return b
}

func CreateBook(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
	w.Header().Set("Content-Type", "application/json")
	fmt.Println("now handling URL Path:", r.URL.Path)

	var newBook Book
	err := json.NewDecoder(r.Body).Decode(&newBook)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	nb := ceateBookMongo(newBook)

	json.NewEncoder(w).Encode(nb)
}

func ChangeBook(w http.ResponseWriter, r *http.Request) {
	if r.Method != "PUT" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
	w.Header().Set("Content-Type", "application/json")
	fmt.Println("now handling URL Path:", r.URL.Path)

	var book Book
	err := json.NewDecoder(r.Body).Decode(&book)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	//
	b, err := changeBookMongo(book)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
	}
	json.NewEncoder(w).Encode(b)
}
func changeBookMongo(book Book) (Book, error) {
	ctx := context.TODO()
	opts := options.Client().ApplyURI("mongodb://localhost:27017")
	// Get client to work to mongodb server
	client, err := mongo.Connect(opts)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Disconnect(ctx) // close current connection
	// Create new datebase and new collection
	bsDB := client.Database("booksdb")
	booksCollection := bsDB.Collection("books")
	//-----------------------
	r, err := booksCollection.UpdateOne(
		ctx,
		bson.M{"_id": book.ID},

		bson.D{
			{Key: "$set",
				Value: bson.M{"author": book.Author,
					"isbn":      book.ISBN,
					"publisher": book.Publisher,
					"title":     book.Title,
					"year":      book.Year}},
		},
	)
	if r.ModifiedCount > 0 {
		return book, nil
	}
	if err != nil {
		return book, err
	}
	return book, errors.New("Object not found.")
}

func DeleteBookById(w http.ResponseWriter, r *http.Request) {
	if r.Method != "DELETE" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
	w.Header().Set("Content-Type", "application/json")
	id := r.URL.Query().Get("id")
	objectID, err := bson.ObjectIDFromHex(id)
	result, err := deleteBookById(objectID) //booksCollection.DeleteOne(ctx, bson.M{"ID": id})
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
	}
	if !result {
		http.Error(w, fmt.Sprintf("Book with id=%s not found", id), http.StatusNotFound)
	}
}

func deleteBookById(id bson.ObjectID) (bool, error) {
	ctx := context.TODO()
	opts := options.Client().ApplyURI("mongodb://localhost:27017")
	// Get client to work to mongodb server
	client, err := mongo.Connect(opts)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Disconnect(ctx) // close current connection
	// Create new datebase and new collection
	bsDB := client.Database("booksdb")
	booksCollection := bsDB.Collection("books")
	//---------------------------------------------
	r, err := booksCollection.DeleteOne(ctx, bson.M{"_id": id})
	if r.DeletedCount > 0 {
		return true, nil
	}
	if err != nil {
		return false, err
	}
	return false, nil
}

func main() {
	mux := http.NewServeMux() // Multiplexer

	// Добавляем маршруты к роутеру
	mux.HandleFunc("GET /books/", GetBooks)
	mux.HandleFunc("GET /books/{id}/", GetBookById)
	mux.HandleFunc("POST /books/", CreateBook)
	mux.HandleFunc("PUT /books/", ChangeBook)
	mux.HandleFunc("DELETE /books/{id}", DeleteBookById)

	fmt.Println("Start local web server...")

	// Передаем в ListenAndServer наш роутер(mux)
	log.Fatal(http.ListenAndServe("localhost"+port, mux))

}
