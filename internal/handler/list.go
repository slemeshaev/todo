package handler

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	todo "github.com/slemeshaev/todo/internal/models"
	"github.com/slemeshaev/todo/internal/service"
)

func (h *Handler) createList(c *gin.Context) {
	userId, err := getUserId(c)
	if err != nil {
		return
	}

	var input todo.TodoList
	if err := c.BindJSON(&input); err != nil {
		newBindingErrorResponse(c, err)
		return
	}

	id, err := h.services.TodoList.Create(userId, input)
	if err != nil {
		newInternalErrorResponse(c, err)
		return
	}

	c.JSON(http.StatusCreated, map[string]any{
		"id": id,
	})
}

type getAllListsResponse struct {
	Data []todo.TodoList `json:"data"`
}

// getAllLists returns the lists of the user, cancelling the query when the client disconnects.
func (h *Handler) getAllLists(c *gin.Context) {
	userId, err := getUserId(c)
	if err != nil {
		return
	}

	lists, err := h.services.TodoList.GetAll(c.Request.Context(), userId)
	if err != nil {
		newInternalErrorResponse(c, err)
		return
	}

	if lists == nil {
		lists = []todo.TodoList{}
	}

	c.JSON(http.StatusOK, getAllListsResponse{
		Data: lists,
	})
}

func (h *Handler) getListById(c *gin.Context) {
	userId, err := getUserId(c)
	if err != nil {
		return
	}

	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		newErrorResponse(c, http.StatusBadRequest, "invalid id param")
		return
	}

	list, err := h.services.TodoList.GetById(c.Request.Context(), userId, id)
	if err != nil {
		if errors.Is(err, service.ErrListNotFound) {
			newErrorResponse(c, http.StatusNotFound, err.Error())
			return
		}

		newInternalErrorResponse(c, err)
		return
	}

	c.JSON(http.StatusOK, list)
}

func (h *Handler) updateList(c *gin.Context) {
	userId, err := getUserId(c)
	if err != nil {
		return
	}

	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		newErrorResponse(c, http.StatusBadRequest, "invalid id param")
		return
	}

	var input todo.UpdateListInput
	if err := c.BindJSON(&input); err != nil {
		newBindingErrorResponse(c, err)
		return
	}

	if err := h.services.TodoList.Update(c.Request.Context(), userId, id, input); err != nil {
		if errors.Is(err, service.ErrListNotFound) {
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

func (h *Handler) deleteList(c *gin.Context) {
	userId, err := getUserId(c)
	if err != nil {
		return
	}

	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		newErrorResponse(c, http.StatusBadRequest, "invalid id param")
		return
	}

	if err := h.services.TodoList.Delete(c.Request.Context(), userId, id); err != nil {
		if errors.Is(err, service.ErrListNotFound) {
			newErrorResponse(c, http.StatusNotFound, err.Error())
			return
		}

		newInternalErrorResponse(c, err)
		return
	}

	c.Status(http.StatusNoContent)
}
