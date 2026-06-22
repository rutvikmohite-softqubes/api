package controllers

import (
	"gin-todo-api/config"
	"math"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type Portfolio struct {
	ID         uint    `gorm:"primaryKey" json:"id"`
	Type       string  `json:"type" binding:"required,oneof=stock crypto"`
	Name       string  `json:"name" binding:"required"`
	BuyingDate string  `json:"buying_date" binding:"required"`
	Price      float64 `json:"price" binding:"required"`
	PricePer   float64 `json:"price_per" binding:"required"`
	Quantity   float64 `json:"quantity" binding:"required"`
}

func CreatePortfolio(c *gin.Context) {
	var req Portfolio

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	if err := config.DB.Create(&req).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Portfolio added successfully",
		"data":    req,
	})
}
func UpdatePortfolio(c *gin.Context) {
	id := c.Param("id")

	var portfolio Portfolio

	if err := config.DB.First(&portfolio, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Portfolio not found",
		})
		return
	}

	var req Portfolio

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	portfolio.Type = req.Type
	portfolio.Name = req.Name
	portfolio.BuyingDate = req.BuyingDate
	portfolio.Price = req.Price
	portfolio.PricePer = req.PricePer
	portfolio.Quantity = req.Quantity

	if err := config.DB.Save(&portfolio).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Portfolio updated successfully",
		"data":    portfolio,
	})
}
func DeletePortfolio(c *gin.Context) {
	id := c.Param("id")

	result := config.DB.Delete(&Portfolio{}, id)

	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": result.Error.Error(),
		})
		return
	}

	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Portfolio not found",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Portfolio deleted successfully",
	})
}
func GetPortfolios(c *gin.Context) {
	page, err := strconv.Atoi(c.DefaultQuery("page", "1"))
	if err != nil || page < 1 {
		page = 1
	}

	limit := 10
	offset := (page - 1) * limit

	var portfolios []Portfolio
	var total int64

	// Count total records
	config.DB.Model(&Portfolio{}).Count(&total)

	// Fetch paginated data
	if err := config.DB.
		Limit(limit).
		Offset(offset).
		Find(&portfolios).Error; err != nil {

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"page":        page,
		"per_page":    limit,
		"total":       total,
		"total_pages": int(math.Ceil(float64(total) / float64(limit))),
		"data":        portfolios,
	})
}
