package routes

import (
	"test-back-go/controllers"

	"github.com/labstack/echo/v4"
)

func RegisterRoutes(e *echo.Echo) {
	// user path
	e.GET("/user/all", controllers.ListUsers)
	e.GET("/user/:id", controllers.GetUserByID)
	e.POST("/user", controllers.CreateUser)
	e.PATCH("/user/add/balance/:id", controllers.AddUserBalance)
	e.PATCH("/user/deduct/balance/:id", controllers.DeductUserBalance)

	// Product path
	e.POST("/product", controllers.CreateProduct)
	e.GET("/product/list", controllers.ListProducts)
	e.GET("/product/:id", controllers.GetProductByID)

	// commission path
	e.GET("/commission/:id", controllers.GetCommissionByID)
	e.GET("/commission/list", controllers.ListCommissions)
	e.POST("/commission/distribute", controllers.DistributeCommission)

	// affiliate path
	e.POST("/affiliate", controllers.CreateAffiliate)
	e.GET("/affiliate/list", controllers.ListAffiliates)
	e.GET("/affiliate/:id", controllers.GetAffiliateByID)

	// buy path
	e.POST("/users/:id/buy", controllers.BuyProductByUser)

	// error path
	e.Any("*", func(c echo.Context) error {
		return c.JSON(404, map[string]string{
			"error":   "Path not found",
			"message": "This route does not exist. Please check your URL.",
		})
	})

}
