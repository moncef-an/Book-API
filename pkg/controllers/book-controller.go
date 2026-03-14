package controllers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
	"github.com/moncef-an/book-stor/pkg/models"
	"github.com/moncef-an/book-stor/pkg/utils"
)

var NewBook models.Book
func GetBooks(w http.ResponseWriter , r *http.Request){
	newBooks:=models.GetAllBooks()
	res,_:=json.Marshal(newBooks)
	w.Header().Set("content-Type","pkglicaltion/json")
	w.WriteHeader(http.StatusOK)
	w.Write(res)
}

func GetBookById(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r) 
	bookId := vars["bookId"]
	ID ,err:=strconv.ParseInt(bookId,0,0)
	if err!=nil{
		fmt.Println("error while parssing")
	}
	bookDetails,_:=models.GetBookByID(ID)
	res,_:=json.Marshal(bookDetails)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(res)
}

func CreateBook(w http.ResponseWriter, r *http.Request){
	CreateBook:=&models.Book{}
	utils.Parsebody(r,CreateBook)
	b:=CreateBook.Createbook()
	res,_:=json.Marshal(b)
	w.WriteHeader(http.StatusOK)
	w.Write(res)
}

func DeleteBook(w http.ResponseWriter, r *http.Request){
	vars :=mux.Vars(r)
	bookId := vars["bookId"]
	ID ,err :=strconv.ParseInt(bookId,0,0)
	if err !=nil{
		fmt.Println("Error while parssing")
	}
	book:=models.DeleteBook(ID)
	res,_:=json.Marshal(book)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(res)
}

func UpdateBook(w http.ResponseWriter, r *http.Request){
	var updateBook = &models.Book{}
	utils.Parsebody(r,updateBook)
	vars:=mux.Vars(r)
	bookId:=vars["bookID"]
	ID,err:=strconv.ParseInt(bookId,0,0)
	if err !=nil{
		fmt.Println("error while parssing")
	}
	bookDetails ,db :=models.GetBookByID(ID)
	if updateBook.Name !=""{
		bookDetails.Name = updateBook.Name
	}
	if updateBook.Author !=""{
		bookDetails.Author = updateBook.Author
	}
	if updateBook.Publication !=""{
		bookDetails.Publication = updateBook.Publication
	}
	db.Save(&bookDetails)
	res,_:=json.Marshal(bookDetails)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(res)
}