package main

import (
	"bytes"
	"encoding/json"

	//"io"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

// w - responseWriter (куда записывать ответ)
// r = request (откуда брать запрос)
func Test_Create(t *testing.T) {
	var newBook Book
	newBook.Author = "Author Test"
	newBook.ISBN = "000-0-000-00000-0"
	newBook.Publisher = "Publisher Test"
	newBook.Title = "Title"
	newBook.Year = 2026

	b, err := json.Marshal(newBook)
	r, err := http.NewRequest("POST", "http://127.0.0.1:3000/books", bytes.NewReader(b))
	if err != nil {
		log.Fatal(err)
	}

	w := httptest.NewRecorder()
	CreateBook(w, r)
	act := w.Body.Bytes()
	var b1 Book
	err = json.Unmarshal(act, &b1)
	if err != nil {
		fmt.Println("Ошибка:", err)
		return
	}
	if b1.Title != newBook.Title {
		t.Fatalf("Expected %s, but got %s", b1.Title, newBook.Title)
	}

	resCode := w.Result().StatusCode
	if resCode != 200 {
		t.Fatalf("Expected 200, but got: %d", resCode)
	}
}

func Test_Get(t *testing.T) {

	r, err := http.NewRequest("GET", "http://127.0.0.1:3000/books", nil)
	if err != nil {
		log.Fatal(err)
	}

	w := httptest.NewRecorder()
	GetBooks(w, r)

	act := w.Body.Bytes()
	var bs []Book
	err = json.Unmarshal(act, &bs)
	if err != nil {
		fmt.Println("Ошибка:", err)
		return
	}
	if bs == nil {
		t.Fatalf("Is not nil!")
	}
	resCode := w.Result().StatusCode
	if resCode != 200 {
		t.Fatalf("Expected 200, but got: %d", resCode)
	}

}

func Test_GetId(t *testing.T) {

	r, err := http.NewRequest("GET", "http://127.0.0.1:3000/books/?id=6b228cd19a8e6dde6f1c49bc", nil)
	if err != nil {
		log.Fatal(err)
	}

	w := httptest.NewRecorder()
	GetBookById(w, r)

	act := w.Body.Bytes()
	var b Book
	err = json.Unmarshal(act, &b)
	if err != nil {
		fmt.Println("Ошибка:", err)
		return
	}
	resCode := w.Result().StatusCode
	if resCode != 200 {
		t.Fatalf("Expected 200, but got: %d", resCode)
	}

}
func Test_Change(t *testing.T) {

	var oldBook Book
	id, _ := bson.ObjectIDFromHex("6b228cd19a8e6dde6f1c49bc")
	oldBook.ID = id
	oldBook.Author = "Author Test"
	oldBook.ISBN = "000-0-000-00000-0"
	oldBook.Publisher = "Publisher Test"
	oldBook.Title = "Title" + time.Now().GoString()
	oldBook.Year = 2026
	ob, err := json.Marshal(oldBook)
	r, err := http.NewRequest("PUT", "http://127.0.0.1:3000/books/", bytes.NewReader(ob))
	if err != nil {
		log.Fatal(err)
	}

	w := httptest.NewRecorder()
	ChangeBook(w, r)

	act := w.Body.Bytes()
	var b Book
	err = json.Unmarshal(act, &b)
	if err != nil {
		fmt.Println("Ошибка:", err)
		return
	}
	resCode := w.Result().StatusCode
	if resCode != 200 {
		t.Fatalf("Expected 200, but got: %d", resCode)
	}

}
func Test_DeleteId(t *testing.T) {

	r, err := http.NewRequest("GET", "http://127.0.0.1:3000/books/?id=6b228cd19a8e6dde6f1c49bc", nil)
	if err != nil {
		log.Fatal(err)
	}

	w := httptest.NewRecorder()
	DeleteBookById(w, r)

	act := w.Body.Bytes()
	var b bool
	err = json.Unmarshal(act, &b)
	if err != nil {
		fmt.Println("Ошибка:", err)
		return
	}
	resCode := w.Result().StatusCode
	if resCode != 200 {
		t.Fatalf("Expected 200, but got: %d", resCode)
	}

}
