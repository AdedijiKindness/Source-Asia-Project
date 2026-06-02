package handlers

import (
	"fmt"
	"net/http"
	"productCatalog/DB"
	"sort"
	"strconv"

	"github.com/gin-gonic/gin"
)

func FetchProduct(ctx *gin.Context) {
	allProducts := make(DB.Storage)

	limit := 5
	offset := 0

	if rawLimit := ctx.Query("limit"); rawLimit != "" {
		parsedLimit, err := strconv.Atoi(rawLimit)
		if err != nil || parsedLimit < 0 {
			ctx.AbortWithStatusJSON(http.StatusBadRequest, gin.H{
				"status":  "error",
				"message": "limit must be a non-negative integer",
			})
			return
		}
		limit = parsedLimit
	}

	if rawOffset := ctx.Query("offset"); rawOffset != "" {
		parsedOffset, err := strconv.Atoi(rawOffset)
		if err != nil || parsedOffset < 0 {
			ctx.AbortWithStatusJSON(http.StatusBadRequest, gin.H{
				"status":  "error",
				"message": "offset must be a non-negative integer",
			})
			return
		}
		offset = parsedOffset
	}

	productSKUs := make([]string, 0, len(DB.ProductStorage))
	for sku := range DB.ProductStorage {
		productSKUs = append(productSKUs, sku)
	}
	sort.Strings(productSKUs)

	if offset > len(productSKUs) {
		offset = len(productSKUs)
	}

	end := offset + limit
	if end > len(productSKUs) {
		end = len(productSKUs)
	}

	for _, sku := range productSKUs[offset:end] {
		product := DB.ProductStorage[sku]
		responseProduct := DB.Product{
			Sku:  product.Sku,
			Name: product.Name,
		}

		if len(product.ImageUrls) > 2 {
			responseProduct.ImageUrls = append([]string(nil), product.ImageUrls[:2]...)
		} else {
			responseProduct.ImageUrls = append([]string(nil), product.ImageUrls...)
		}

		if len(product.VideoUrls) > 2 {
			responseProduct.VideoUrls = append([]string(nil), product.VideoUrls[:2]...)
		} else {
			responseProduct.VideoUrls = append([]string(nil), product.VideoUrls...)
		}

		allProducts[sku] = responseProduct
	}

	ctx.JSON(http.StatusOK, gin.H{
		"success":  "true",
		"products": allProducts,
	})
	return
}

func FetchById(ctx *gin.Context) {
	id := ctx.Param("id")
	if id == "" {
		ctx.AbortWithStatusJSON(http.StatusBadRequest, gin.H{
			"status":  "error",
			"message": "enter valid or not null id",
		})
		return
	}
	info, exists := DB.ProductStorage[id]
	if !exists {
		ctx.AbortWithStatusJSON(http.StatusNotFound, gin.H{
			"status": "error",
			"error":  fmt.Sprintf("Product with id: %v not found", id),
		})
		return
	}
	ctx.JSON(http.StatusFound, gin.H{
		"product": info,
	})
	return
}
