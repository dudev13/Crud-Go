package routes

import (
	"github.com/dudev13/Crud-Go/src/controller"
	"github.com/gin-gonic/gin"
)

func InitRoutes(r *gin.RouterGroup) {

	r.GET("/getUserById/:userID", controller.FindUserById)
	r.GET("/getUserByEmail/:userEmail", controller.FindUserByEmail)
	r.POST("/createUser/", controller.CreateUser)
	r.PUT("/updateUser/:userID", controller.UpdateUser)
	r.DELETE("/deleteUser/:userID", controller.DeleteUser)

}
