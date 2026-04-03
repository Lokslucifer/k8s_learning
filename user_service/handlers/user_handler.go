package handlers

import (
	"errors"

	"net/http"
	customerrors "user-service/custom_errors"
	"user-service/dto"

	"github.com/gin-gonic/gin"
)

func (h *Handler) CreateUserHandler(c *gin.Context) {

	var createUserRequest dto.CreateUserDTO

	err := c.BindJSON(&createUserRequest)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": gin.H{
				"message": customerrors.ErrBadRequest.Error(),
			},
		})
		return
	}
	userID, err := h.ser.CreateNewUser(c, &createUserRequest)

	if err != nil {
		if errors.Is(err, customerrors.ErrUserAlreadyExists) {
			c.JSON(http.StatusConflict, gin.H{
				"error": gin.H{
					"message": customerrors.ErrUserAlreadyExists.Error(),
				},
			})
			return
		} else {

			c.JSON(http.StatusInternalServerError, gin.H{
				"error": gin.H{
					"message": customerrors.ErrInternalServer.Error(),
				},
			})

			return
		}
	}
	c.JSON(http.StatusCreated, gin.H{
		"ID":      userID,
		"message": "Created successful",
	})

}

func (h *Handler) GetAllUsersHandler(c *gin.Context) {

	users, err := h.ser.GetAllUsers(c)

	if err != nil {

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": gin.H{
				"message": customerrors.ErrInternalServer.Error(),
			},
		})

		return

	}
	c.JSON(http.StatusOK, gin.H{
		"users": users,
	})

}
