package handler

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	todo "github.com/slemeshaev/todo/internal/models"
	"github.com/slemeshaev/todo/internal/service"
)

func (h *Handler) createItem(c *gin.Context) {
	userId, err := getUserId(c)
	if err != nil {
		return
	}

	listId, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		newErrorResponse(c, http.StatusBadRequest, "invalid list id param")
		return
	}

	var input todo.TodoItem
	if err := c.BindJSON(&input); err != nil {
		newErrorResponse(c, http.StatusBadRequest, "invalid request body")
		return
	}

	id, err := h.services.TodoItem.Create(userId, listId, input)
	if err != nil {
		if errors.Is(err, service.ErrListNotFound) {
			newErrorResponse(c, http.StatusNotFound, err.Error())
			return
		}

		newInternalErrorResponse(c, err)
		return
	}

	c.JSON(http.StatusCreated, map[string]any{
		"id": id,
	})
}

func (h *Handler) getAllItems(c *gin.Context) {
	userId, err := getUserId(c)
	if err != nil {
		return
	}

	listId, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		newErrorResponse(c, http.StatusBadRequest, "invalid list id param")
		return
	}

	items, err := h.services.TodoItem.GetAll(userId, listId)
	if err != nil {
		if errors.Is(err, service.ErrListNotFound) {
			newErrorResponse(c, http.StatusNotFound, err.Error())
			return
		}

		newInternalErrorResponse(c, err)
		return
	}

	if items == nil {
		items = []todo.TodoItem{}
	}

	c.JSON(http.StatusOK, items)
}

func (h *Handler) getItemById(c *gin.Context) {
	userId, err := getUserId(c)
	if err != nil {
		return
	}

	itemId, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		newErrorResponse(c, http.StatusBadRequest, "invalid item id param")
		return
	}

	item, err := h.services.TodoItem.GetById(userId, itemId)
	if err != nil {
		if errors.Is(err, service.ErrItemNotFound) {
			newErrorResponse(c, http.StatusNotFound, err.Error())
			return
		}

		newInternalErrorResponse(c, err)
		return
	}

	c.JSON(http.StatusOK, item)
}

func (h *Handler) updateItem(c *gin.Context) {
	userId, err := getUserId(c)
	if err != nil {
		return
	}

	itemId, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		newErrorResponse(c, http.StatusBadRequest, "invalid item id param")
		return
	}

	var input todo.UpdateItemInput
	if err := c.BindJSON(&input); err != nil {
		newErrorResponse(c, http.StatusBadRequest, "invalid request body")
		return
	}

	if err := h.services.TodoItem.Update(userId, itemId, input); err != nil {
		if errors.Is(err, service.ErrItemNotFound) {
			newErrorResponse(c, http.StatusNotFound, err.Error())
			return
		}

		if errors.Is(err, service.ErrNothingToUpdate) {
			newErrorResponse(c, http.StatusBadRequest, err.Error())
			return
		}

		newInternalErrorResponse(c, err)
		return
	}

	c.JSON(http.StatusOK, statusResponse{"ok"})
}

func (h *Handler) deleteItem(c *gin.Context) {
	userId, err := getUserId(c)
	if err != nil {
		return
	}

	itemId, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		newErrorResponse(c, http.StatusBadRequest, "invalid item id param")
		return
	}

	if err := h.services.TodoItem.Delete(userId, itemId); err != nil {
		if errors.Is(err, service.ErrItemNotFound) {
			newErrorResponse(c, http.StatusNotFound, err.Error())
			return
		}

		newInternalErrorResponse(c, err)
		return
	}

	c.JSON(http.StatusNoContent, statusResponse{"ok"})
}
