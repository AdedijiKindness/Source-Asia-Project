package handlers

import (
	"fmt"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/gin-gonic/gin"

	"productCatalog/DB"
)

func AddProduct(ctx *gin.Context) {
	var newProduct DB.Product

	err := ctx.ShouldBindBodyWithJSON(&newProduct)

	if err != nil {
		ctx.AbortWithStatusJSON(404, gin.H{
			"status": "error",
			"error":  err.Error(),
		})
		return
	} else {
		_, exists := DB.ProductStorage[newProduct.Sku]
		if exists {
			ctx.AbortWithStatusJSON(http.StatusConflict, gin.H{
				"status":  "rejected",
				"message": "product already exists",
			})
			return
		} else {
			if newProduct.Name == "" || newProduct.Sku == "" {
				ctx.AbortWithStatusJSON(http.StatusBadRequest, gin.H{
					"status":  "rejected",
					"message": "empty name or sku field not allowed",
				})
				return
			}

			for _, imgUrl := range newProduct.ImageUrls {
				if !strings.HasPrefix(imgUrl, "https://") && !strings.HasPrefix(imgUrl, "http://") || utf8.RuneCountInString(imgUrl) > 2048 {
					ctx.JSON(http.StatusBadRequest, gin.H{
						"status":      "rejected",
						"url_support": fmt.Sprintf("invalid image Url links not allowed, supports only: http://, https://"),
						"url_length":  "url links with more than 2048 characters not allowed",
						"bad_url":     imgUrl,
					})
					return
				}
				for _, vidUrl := range newProduct.VideoUrls {
					if !strings.HasPrefix(vidUrl, "https://") && !strings.HasPrefix(vidUrl, "http://") || utf8.RuneCountInString(vidUrl) > 2048 {
						ctx.JSON(http.StatusBadRequest, gin.H{
							"status":     "rejected",
							"message":    fmt.Sprintf("invalid video Url links not allowed, supports only: http://, https://"),
							"url_length": "url links with more than 2048 characters not allowed",
							"bad_url":    vidUrl,
						})
						return
					}
				}
			}

		}

		DB.ProductStorage[newProduct.Sku] = DB.Product{Name: newProduct.Name, ImageUrls: newProduct.ImageUrls, VideoUrls: newProduct.VideoUrls, Sku: newProduct.Sku}
		ctx.JSON(http.StatusOK, gin.H{
			"status":    "saved",
			"message":   "product saved to database",
			"productId": newProduct.Sku})
		return
	}
}
