package handlers

import (
	"net/http"
	"productCatalog/DB"
	"strings"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
)

type AddedUrls struct {
	ImageUrls []string `json:"image_urls"`
	VideoUrls []string `json:"video_urls"`
}

func UpdateProductMedia(ctx *gin.Context) {
	id := ctx.Param("id")
	data, exists := DB.ProductStorage[id]
	if !exists {
		ctx.AbortWithStatusJSON(http.StatusNotFound, gin.H{
			"status":  "not found",
			"message": "Unknown id not found",
		})
		return
	}
	var urlsAdded AddedUrls
	err := ctx.ShouldBindBodyWithJSON(&urlsAdded)
	if err != nil {
		ctx.AbortWithStatusJSON(http.StatusBadRequest, gin.H{
			"status": "rejected",
			"error":  "could not process your request",
		})
	} else {
		if urlsAdded.ImageUrls == nil && urlsAdded.VideoUrls == nil {
			ctx.AbortWithStatusJSON(http.StatusBadRequest, gin.H{
				"status":  "rejected",
				"message": "cannot append nil data to slice",
			})
			return
		}
		if urlsAdded.ImageUrls != nil {
			for _, eachUrl := range urlsAdded.ImageUrls {
				if !strings.HasPrefix(eachUrl, "https://") && !strings.HasPrefix(eachUrl, "http://") || utf8.RuneCountInString(eachUrl) > 2048 {
					data.AppendImageUrl(eachUrl)
				}
			}
		}
		if urlsAdded.VideoUrls != nil {
			for _, eachUrl := range urlsAdded.VideoUrls {
				if !strings.HasPrefix(eachUrl, "https://") && !strings.HasPrefix(eachUrl, "http://") || utf8.RuneCountInString(eachUrl) > 2048 {
					data.AppendImageUrl(eachUrl)
				}
			}
		}
		ctx.JSON(http.StatusOK, gin.H{
			"status":  "ok",
			"message": "Product url updated",
		})
	}

}
