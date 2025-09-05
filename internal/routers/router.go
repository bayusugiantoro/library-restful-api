package routers

import (
	"library-restful-api/internal/controllers"
	"library-restful-api/internal/middlewares"
	"library-restful-api/internal/repositories"
	"library-restful-api/internal/services"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

func SetupRouter(db *gorm.DB, logger *zap.Logger) *gin.Engine {
	bookRepo := repositories.NewBookRepository(db)
	userRepo := repositories.NewUserRepository(db)
	borrowRepo := repositories.NewBorrowRepository(db)

	bookService := services.NewBookService(bookRepo)
	userService := services.NewUserService(userRepo)
	borrowService := services.NewBorrowService(borrowRepo, bookRepo)

	bookController := controllers.NewBookController(bookService, logger)
	authController := controllers.NewAuthController(userService, logger)
	borrowController := controllers.NewBorrowController(borrowService, logger)

	r := gin.New()
	r.Use(gin.Recovery())

	// Authentication routes (public)
	r.POST("/auth/register", authController.Register)
	r.POST("/auth/login", authController.Login)

	// Books routes (protected)
	books := r.Group("/library")
	books.Use(middlewares.JWTAuthMiddleware())
	{
		books.GET("/books", bookController.GetBooks)                    // Admin & User: Get all books
		books.GET("/books/:id", bookController.GetBookByID)             // Admin & User: Get book by ID
		books.POST("/books", middlewares.AdminOnly(), bookController.CreateBook)       // Admin only: Create book
		books.PUT("/books/:id", middlewares.AdminOnly(), bookController.UpdateBook)    // Admin only: Update book
		books.DELETE("/books/:id", middlewares.AdminOnly(), bookController.DeleteBook) // Admin only: Delete book
	}

	// Borrows routes (protected)
	borrows := r.Group("/library")
	borrows.Use(middlewares.JWTAuthMiddleware())
	{
		borrows.GET("/borrows", middlewares.AdminOnly(), borrowController.GetBorrows)                           // Admin only: Get all borrows
		borrows.GET("/borrows/:id", borrowController.GetBorrowByID)                    // Admin & User: Get borrow by ID (permission-based)
		borrows.POST("/borrows", middlewares.UserOnly(), borrowController.CreateBorrow)                        // User only: Create borrow
		borrows.PATCH("/borrows/:id/return", middlewares.AdminOnly(), borrowController.ReturnBorrow)           // Admin only: Return borrow
		borrows.DELETE("/borrows/:id", middlewares.AdminOnly(), borrowController.DeleteBorrow) // Admin only: Delete borrow
		borrows.GET("/borrows/history/me", borrowController.GetUserHistory)                    // User only: Get user history
	}

	return r
}

// SetupTestRouter untuk testing tanpa logger
func SetupTestRouter(r *gin.Engine, authController *controllers.AuthController, bookController *controllers.BookController, borrowController *controllers.BorrowController) {
	// Authentication routes (public)
	r.POST("/auth/register", authController.Register)
	r.POST("/auth/login", authController.Login)

	// Books routes (protected)
	books := r.Group("/library")
	books.Use(middlewares.JWTAuthMiddleware())
	{
		books.GET("/books", bookController.GetBooks)                    // Admin & User: Get all books
		books.GET("/books/:id", bookController.GetBookByID)             // Admin & User: Get book by ID
		books.POST("/books", middlewares.AdminOnly(), bookController.CreateBook)       // Admin only: Create book
		books.PUT("/books/:id", middlewares.AdminOnly(), bookController.UpdateBook)    // Admin only: Update book
		books.DELETE("/books/:id", middlewares.AdminOnly(), bookController.DeleteBook) // Admin only: Delete book
	}

	// Borrows routes (protected)
	borrows := r.Group("/library")
	borrows.Use(middlewares.JWTAuthMiddleware())
	{
		borrows.GET("/borrows", middlewares.AdminOnly(), borrowController.GetBorrows)                           // Admin only: Get all borrows
		borrows.GET("/borrows/:id", borrowController.GetBorrowByID)                    // Admin & User: Get borrow by ID (permission-based)
		borrows.POST("/borrows", middlewares.UserOnly(), borrowController.CreateBorrow)                        // User only: Create borrow
		borrows.PATCH("/borrows/:id/return", middlewares.AdminOnly(), borrowController.ReturnBorrow)           // Admin only: Return borrow
		borrows.DELETE("/borrows/:id", middlewares.AdminOnly(), borrowController.DeleteBorrow) // Admin only: Delete borrow
		borrows.GET("/borrows/history/me", borrowController.GetUserHistory)                    // User only: Get user history
	}
} 