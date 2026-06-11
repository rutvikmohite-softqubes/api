package controllers

import (
	"gin-todo-api/config"
	"math"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type Dividend struct {
	ID           uint    `gorm:"primaryKey" json:"id"`
	StockName    string  `json:"stock_name" binding:"required"`
	Dividend     float64 `json:"dividend" binding:"required"`
	ExDate       string  `json:"ex_date" binding:"required"`
	CurrentPrice string  `json:"current_price" binding:"required"`
}

func CreateDividend(c *gin.Context) {

	var req Dividend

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
		"message": "Dividend added successfully",
		"data":    req,
	})
}
func UpdateDividend(c *gin.Context) {

	id := c.Param("id")

	var req Dividend

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	var dividend Dividend

	if err := config.DB.First(&dividend, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Record not found",
		})
		return
	}

	dividend.StockName = req.StockName
	dividend.Dividend = req.Dividend
	dividend.ExDate = req.ExDate
	dividend.CurrentPrice = req.CurrentPrice

	if err := config.DB.Save(&dividend).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Dividend updated successfully",
		"data":    dividend,
	})
}
func DeleteDividend(c *gin.Context) {

	id := c.Param("id")

	if err := config.DB.Delete(&Dividend{}, id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Dividend deleted successfully",
	})
}
func GetDividends(c *gin.Context) {

	page, err := strconv.Atoi(c.DefaultQuery("page", "1"))
	if err != nil || page < 1 {
		page = 1
	}

	limit := 10
	offset := (page - 1) * limit

	var dividends []Dividend
	var total int64

	config.DB.Model(&Dividend{}).Count(&total)

	if err := config.DB.
		Limit(limit).
		Offset(offset).
		Find(&dividends).Error; err != nil {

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
		"data":        dividends,
	})
}
