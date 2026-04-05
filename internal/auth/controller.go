package auth

import(
	"net/http"
	"github.com/gin-gonic/gin"
	"github.com/Vivek-Prakash1307/finance/internal/utils"
)

var authService *AuthService

func InitAuthController(service *AuthService) {
	authService = service
}

type SignupRequest struct {
	Name     string `json:"name" binding:"required"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
	Role     string `json:"role" binding:"required"`
}

type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

func SignupHandler(c *gin.Context) {
	var req SignupRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, 400, "Invalid request body")
		return
	}

	if err := utils.ValidateSignup(req.Name, req.Email, req.Password); err != nil {
		utils.ErrorResponse(c, 400, err.Error())
		return
	}

	err := authService.Signup(req.Name, req.Email, req.Password, req.Role)
	if err != nil {
		utils.ErrorResponse(c, 500, err.Error())
		return
	}

	utils.SuccessResponse(c, "User created successfully", nil)
}

func LoginHandler(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, 400, "Invalid request")
		return
	}

	token, err := authService.Login(req.Email, req.Password)
	if err != nil {
		utils.ErrorResponse(c, 401, "Invalid credentials")
		return
	}

	utils.SuccessResponse(c, "Login successful", gin.H{
		"token": token,
	})
}

func GetUsersHandler(c *gin.Context){
	c.JSON(http.StatusOK,gin.H{
		"message":"Get Users route working",
	})
}

func CreateUserHandler(c *gin.Context){
	c.JSON(http.StatusOK,gin.H{
		"message":"Create user route working",
	})
}

func UpdateUserHandler(c *gin.Context){
	c.JSON(http.StatusOK,gin.H{
		"message":"update user route working",
	})
}