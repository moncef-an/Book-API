package models

import (
	"github.com/jinzhu/gorm"
	"github.com/moncef-an/book-stor/pkg/config"
)

var db *gorm.DB

type Book struct {
	gorm.Model
	Name        string `json:"name"`
	Author      string `json:"author"`
	Publication string `json:"publication"`
}
func init(){
	config.Connect()
	db=config.GetDB()
	db.AutoMigrate(&Book{})
}
func (b *Book)Createbook()*Book{
	db.NewRecord(b)
	db.Create(&b)
	return b
}
func GetAllBooks()[]Book{
	var Books []Book
	db.Find(&Books)
	return Books
}
func GetBookByID(id int64) (*Book,*gorm.DB){
	var getbook Book
	db:=db.Where("id=?",id).Find(&getbook)
	return &getbook ,db
}
func DeleteBook(Id int64) Book{
	var book Book
	db.Where("Id=?",Id).Delete(book)
	return book
}