package repository

import (
	"context"
	"errors"

	"github.com/jmoiron/sqlx"
	todo "github.com/slemeshaev/todo/internal/models"
)

var (
	// ErrNotFound is returned when the record does not exist or belongs to another user.
	ErrNotFound = errors.New("not found")

	// ErrDuplicate is returned when a record with the same unique value already exists.
	ErrDuplicate = errors.New("already exists")
)

type Authorization interface {
	CreateUser(user todo.User) (int, error)
	GetUser(username string) (todo.User, error)
}

type TodoList interface {
	Create(userId int, list todo.TodoList) (int, error)
	GetAll(ctx context.Context, userId int) ([]todo.TodoList, error)
	GetById(ctx context.Context, userId, listId int) (todo.TodoList, error)
	Delete(ctx context.Context, userId, listId int) error
	Update(ctx context.Context, userId, listId int, input todo.UpdateListInput) error
}

type TodoItem interface {
	Create(listId int, item todo.TodoItem) (int, error)
	GetAll(userId, listId int) ([]todo.TodoItem, error)
	GetById(userId, itemId int) (todo.TodoItem, error)
	Delete(userId, itemId int) error
	Update(userId, itemId int, input todo.UpdateItemInput) error
}

type Repository struct {
	Authorization
	TodoList
	TodoItem
}

func NewRepository(db *sqlx.DB) *Repository {
	return &Repository{
		Authorization: NewAuthPostgres(db),
		TodoList:      NewTodolistPostgres(db),
		TodoItem:      NewTodoItemPostgres(db),
	}
}
